//! Bounded JSON-RPC over stdio. One blocking reader when idle. Workers
//! and stream buffers exist only while a command is running.
use super::{
    Result, VERSION,
    history::{CommandKey, History, Snapshot},
    output::{self, Capture},
    status,
};
use serde::Deserialize;
use serde_json::{Value, json};
use std::{
    io::{self, BufRead, Write},
    path::Path,
    process::{Command, Stdio},
    sync::{
        Arc, Mutex,
        atomic::{AtomicBool, Ordering},
    },
    thread,
    time::Duration,
};

const MAX_REQUEST: usize = 1024 * 1024;
const MAX_ACTIVE: usize = 16;
type Cancel = Arc<AtomicBool>;

#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct Request {
    program: String,
    #[serde(default)]
    args: Vec<String>,
    #[serde(default)]
    cwd: String,
    #[serde(default)]
    timeout_ms: u64,
    #[serde(default)]
    output_mode: String,
    #[serde(default)]
    token_budget: usize,
    #[serde(default)]
    retain_output: bool,
    #[serde(default)]
    delta_from: String,
}

fn tools() -> Value {
    let string = json!({"type":"string"});
    json!({"tools":[
        {"name":"run_quiet","description":"Run a trusted non-interactive command with the current user's file and network access. Use raw for data. Check exit_code, both streams and truncated. A failing test can set isError even when the launch succeeded. Never switch launch routes after a failure.",
        "inputSchema":{"type":"object","additionalProperties":false,"required":["program"],"properties":{
          "program":string,"args":{"type":"array","items":string},"cwd":{"type":"string","description":"Absolute working directory"},
          "timeout_ms":{"type":"integer","minimum":1,"maximum":86400000,"default":600000},
          "output_mode":{"type":"string","enum":["auto","smart","raw"]},
          "token_budget":{"type":"integer","minimum":128,"maximum":131072,"description":"Conservative UTF-8 byte allowance shared across streams"},
          "retain_output":{"type":"boolean","description":"Keep up to 4 MiB per stream for up to 10 minutes. Avoid secrets."},
          "delta_from":{"type":"string","description":"Rerun the same command against a retained output_id and compare"}
        }}},
        {"name":"taxfree_status","description":"Inspect server version, launcher and cwd without a new process.",
          "inputSchema":{"type":"object","properties":{"cwd":string},"additionalProperties":false}},
        {"name":"read_output","description":"Read a saved UTF-8 page without another command.",
          "inputSchema":{"type":"object","required":["output_id","stream"],"additionalProperties":false,"properties":{
           "output_id":string,"stream":{"type":"string","enum":["stdout","stderr"]},"offset":{"type":"integer","minimum":0},
           "limit":{"type":"integer","minimum":4,"maximum":65536}
        }}}
    ]})
}

fn execute(args: Value, h: &History, cancel: &AtomicBool) -> Result<Value> {
    let Request {
        program,
        args,
        cwd,
        timeout_ms,
        output_mode,
        token_budget,
        retain_output,
        delta_from,
    } = serde_json::from_value(args)?;
    if program.is_empty()
        || program.starts_with('-')
        || program.contains('\0')
        || args.iter().any(|a| a.contains('\0'))
    {
        return Err("invalid executable or arguments".into());
    }
    if !cwd.is_empty() && (!Path::new(&cwd).is_absolute() || !Path::new(&cwd).is_dir()) {
        return Err("cwd must be an accessible absolute directory".into());
    }
    if timeout_ms > 86400000 || token_budget != 0 && !(128..=131072).contains(&token_budget) {
        return Err("invalid timeout_ms or token_budget".into());
    }
    if !matches!(output_mode.as_str(), "" | "auto" | "smart" | "raw")
        || output_mode == "raw" && !delta_from.is_empty()
    {
        return Err("invalid output_mode or raw with delta_from".into());
    }
    let key = Arc::new(CommandKey(program, args, cwd));
    let before = if !delta_from.is_empty() {
        let previous = h.get(&delta_from)?;
        if previous.command != key {
            return Err("delta_from requires the same program, arguments and cwd".into());
        }
        Some(previous)
    } else {
        None
    };
    let CommandKey(program, args, cwd) = key.as_ref();
    let retain = retain_output || before.is_some();
    let profile = output::detect(program, args, &output_mode);
    let ms = if timeout_ms == 0 { 600000 } else { timeout_ms };
    let (exe, state) = super::launcher();
    if state != "available" {
        return Err(format!("launcher: {state}").into());
    }
    let mut launch = Command::new(exe);
    launch
        .args(["--timeout", &format!("{ms}ms"), "--", program])
        .args(args)
        .stdin(Stdio::null())
        .stdout(Stdio::piped())
        .stderr(Stdio::piped());
    if !cwd.is_empty() {
        launch.current_dir(cwd);
    }
    #[cfg(windows)]
    {
        use std::os::windows::process::CommandExt;
        launch.creation_flags(windows_sys::Win32::System::Threading::CREATE_NO_WINDOW);
    }
    if cancel.load(Ordering::Acquire) {
        return Err("cancelled".into());
    }
    let mut child = launch
        .spawn()
        .map_err(|e| format!("launcher: {e} (check the executable path and cwd)"))?;
    let out_pipe = child.stdout.take().unwrap();
    let err_pipe = child.stderr.take().unwrap();
    #[cfg(unix)]
    let drain = Arc::new(std::sync::OnceLock::new());
    #[cfg(unix)]
    let (out_pipe, err_pipe) = (
        super::platform::Pipe(out_pipe, drain.clone()),
        super::platform::Pipe(err_pipe, drain.clone()),
    );
    let out = thread::spawn(move || Capture::read(out_pipe, profile, retain));
    let err = thread::spawn(move || Capture::read(err_pipe, profile, retain));
    let status = loop {
        if let Some(s) = child.try_wait()? {
            break s;
        }
        if cancel.load(Ordering::Acquire) {
            #[cfg(unix)]
            unsafe {
                libc::kill(child.id() as i32, libc::SIGTERM);
            }
            #[cfg(windows)]
            let _ = child.kill();
            break child.wait()?;
        }
        thread::sleep(Duration::from_millis(10));
    };
    #[cfg(unix)]
    let _ = drain.set(std::time::Instant::now());
    let code = status.code().unwrap_or(125);
    let mut out = out.join().map_err(|_| "stdout reader failed")??;
    let mut err = err.join().map_err(|_| "stderr reader failed")??;
    if cancel.load(Ordering::Acquire) {
        return Err("cancelled".into());
    }
    let mut data = json!({"exit_code":code});
    if retain {
        if let (Some(stdout), Some(stderr)) = (out.saved.take(), err.saved.take()) {
            if let Some(prior) = &before {
                out.delta(&prior.stdout, &stdout);
                err.delta(&prior.stderr, &stderr);
                data["delta"] = json!(true);
            }
            data["output_id"] = json!(h.put(Snapshot {
                command: key,
                stdout,
                stderr
            })?);
        } else {
            data["retention_error"] =
                json!("stream exceeded 4 MiB or is not UTF-8; no snapshot or delta");
        }
    }
    let [(stdout, oc), (stderr, ec)] = output::previews(&out, &err, &output_mode, token_budget);
    data["stdout"] = Value::String(stdout);
    data["stderr"] = Value::String(stderr);
    if oc {
        data["stdout_reduced"] = json!(true)
    }
    if ec {
        data["stderr_reduced"] = json!(true)
    }
    data["truncated"] = json!(oc || ec || data.get("delta").is_some());
    Ok(data)
}

fn result(data: Result<Value>) -> Value {
    match data {
        Ok(v) => {
            let failed = v.get("exit_code").is_some_and(|c| c != 0);
            json!({"isError":failed,"content":[{"type":"text","text":v.to_string()}],"structuredContent":v})
        }
        Err(e) => json!({"isError":true,"content":[{"type":"text","text":e.to_string()}]}),
    }
}
fn write(v: Value) -> io::Result<()> {
    let mut stream = io::stdout().lock();
    serde_json::to_writer(&mut stream, &v)?;
    stream.write_all(b"\n")?;
    stream.flush()
}
fn reply(id: &Value, value: Value) -> io::Result<()> {
    write(json!({"jsonrpc":"2.0","id":id,"result":value}))
}
fn reject(id: &Value, code: i32, message: &str) -> io::Result<()> {
    write(json!({"jsonrpc":"2.0","id":id,"error":{"code":code,"message":message}}))
}

// Drain oversized frames without growing the input buffer indefinitely.
fn frame(r: &mut impl BufRead, buf: &mut Vec<u8>) -> io::Result<bool> {
    buf.clear();
    loop {
        let b = r.fill_buf()?;
        if b.is_empty() {
            return Ok(!buf.is_empty());
        }
        let stop = b.iter().position(|&x| x == b'\n');
        let n = stop.unwrap_or(b.len());
        buf.extend_from_slice(&b[..n.min(MAX_REQUEST + 1 - buf.len())]);
        r.consume(n + usize::from(stop.is_some()));
        if stop.is_some() {
            return Ok(true);
        }
    }
}

pub fn serve() -> Result<i32> {
    let _ = super::launcher();
    let history = Arc::new(History::default());
    let active = Arc::new(Mutex::new(Vec::<(Value, Cancel)>::new()));
    let mut workers: Vec<thread::JoinHandle<()>> = Vec::new();
    let mut stdin = io::stdin().lock();
    let mut buf = Vec::new();
    let read_result = (|| -> Result<()> {
        while frame(&mut stdin, &mut buf)? {
            workers.retain(|w| !w.is_finished());
            if buf.len() > MAX_REQUEST {
                buf = Vec::new();
                reject(&Value::Null, -32600, "request exceeds 1 MiB")?;
                continue;
            }
            let Ok(mut msg) = serde_json::from_slice::<Value>(&buf) else {
                reject(&Value::Null, -32700, "invalid JSON")?;
                continue;
            };
            if buf.capacity() > 65536 {
                buf = Vec::new()
            }
            if msg["jsonrpc"] != "2.0" || !msg["method"].is_string() {
                reject(&Value::Null, -32600, "invalid request")?;
                continue;
            }
            let method = msg["method"].as_str().unwrap();
            let Some(id) = msg.get("id").cloned() else {
                if method == "notifications/cancelled" {
                    for (key, flag) in active.lock().unwrap().iter() {
                        if *key == msg["params"]["requestId"] {
                            flag.store(true, Ordering::Release)
                        }
                    }
                }
                continue;
            };
            match method {
                "initialize" => {
                    let protocol = msg["params"]["protocolVersion"]
                        .as_str()
                        .filter(|s| matches!(*s, "2024-11-05" | "2025-03-26" | "2025-06-18"))
                        .unwrap_or("2025-11-25");
                    reply(
                        &id,
                        json!({"protocolVersion":protocol,"capabilities":{"tools":{}},"serverInfo":{"name":"taxfree","version":VERSION}}),
                    )?;
                }
                "ping" => reply(&id, json!({}))?,
                "tools/list" => reply(&id, tools())?,
                "tools/call" => {
                    let args = msg
                        .get_mut("params")
                        .and_then(|p| p.get_mut("arguments"))
                        .map(Value::take)
                        .unwrap_or_else(|| json!({}));
                    match msg["params"]["name"].as_str() {
                        Some("taxfree_status") => {
                            reply(&id, result(Ok(status(args["cwd"].as_str()))))?
                        }
                        Some("read_output") => reply(&id, result(history.read(args)))?,
                        Some("run_quiet") => {
                            let cancel = Arc::new(AtomicBool::new(false));
                            let mut jobs = active.lock().unwrap();
                            if jobs.len() >= MAX_ACTIVE || jobs.iter().any(|(i, _)| *i == id) {
                                drop(jobs);
                                reject(&id, -32000, "too many active jobs or duplicate id")?;
                                continue;
                            }
                            jobs.push((id.clone(), cancel.clone()));
                            drop(jobs);
                            let jobs = active.clone();
                            let h = history.clone();
                            workers.push(thread::spawn(move || {
                                let value = execute(args, &h, &cancel);
                                jobs.lock().unwrap().retain(|(i, _)| *i != id);
                                if !cancel.load(Ordering::Acquire) {
                                    let _ = reply(&id, result(value));
                                }
                            }));
                        }
                        _ => reject(&id, -32602, "unknown tool")?,
                    }
                }
                _ => reject(&id, -32601, "method not found")?,
            }
        }
        Ok(())
    })();
    for (_, flag) in active.lock().unwrap().iter() {
        flag.store(true, Ordering::Release)
    }
    for w in workers {
        let _ = w.join();
    }
    read_result?;
    Ok(0)
}
