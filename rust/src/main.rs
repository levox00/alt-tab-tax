#![cfg_attr(windows, windows_subsystem = "windows")]

use std::{env, process, time::Duration};

mod history;
mod mcp;
mod output;

#[cfg(windows)]
#[path = "windows.rs"]
mod platform;
#[cfg(unix)]
#[path = "unix.rs"]
mod platform;

const VERSION: &str = env!("CARGO_PKG_VERSION");
type Result<T> = std::result::Result<T, Box<dyn std::error::Error + Send + Sync>>;

fn nonce() -> Result<String> {
    let mut bytes = [0; 16];
    getrandom::fill(&mut bytes)?;
    Ok(format!("{:032x}", u128::from_le_bytes(bytes)))
}

fn duration(mut s: &str) -> Option<Duration> {
    let mut seconds = 0.0;
    while !s.is_empty() {
        let i = s.find(|c: char| !c.is_ascii_digit() && c != '.')?;
        let n = s[..i].parse::<f64>().ok()?;
        s = &s[i..];
        let (unit, factor) = [
            ("ms", 0.001),
            ("us", 1e-6),
            ("µs", 1e-6),
            ("ns", 1e-9),
            ("h", 3600.),
            ("m", 60.),
            ("s", 1.),
        ]
        .into_iter()
        .find(|(u, _)| s.starts_with(u))?;
        seconds += n * factor;
        s = &s[unit.len()..]
    }
    let d = Duration::try_from_secs_f64(seconds).ok()?;
    (!d.is_zero() && d <= Duration::from_secs(86400)).then_some(d)
}

fn usage() -> i32 {
    eprintln!(
        "Usage: taxfree [--timeout 10m] -- program [args...]\n       taxfree --mcp | --version | --doctor | --check-quiet | --check"
    );
    2
}

fn run(args: &[String]) -> Result<i32> {
    if let [flag] = args {
        match flag.as_str() {
            "--mcp" => return mcp::serve(),
            "--version" => {
                println!("taxfree {VERSION}");
                return Ok(0);
            }
            "--help" | "-h" => {
                usage();
                return Ok(0);
            }
            "--doctor" => {
                println!("{}", status(None));
                return Ok(0);
            }
            "--check-quiet" | "--check" => return platform::check(flag == "--check"),
            _ => {}
        }
    }
    if let [flag, mode, parent] = args
        && flag == "--probe-child"
    {
        return platform::probe(mode, parent);
    }
    let (timeout, rest) = match args {
        [flag, duration_arg, rest @ ..] if flag == "--timeout" => (duration(duration_arg), rest),
        [flag, rest @ ..] if flag.starts_with("--timeout=") => (duration(&flag[10..]), rest),
        _ => (Some(Duration::from_secs(600)), args),
    };
    let Some(timeout) = timeout else {
        return Ok(usage());
    };
    let cmd = if let [dash, tail @ ..] = rest
        && dash == "--"
    {
        tail
    } else {
        rest
    };
    if cmd.is_empty() || cmd[0].is_empty() || cmd[0].starts_with('-') {
        return Ok(usage());
    }
    platform::launch(cmd, timeout)
}

// Compare the executable observed at initialization with its current
// metadata. A moved or replaced server must be restarted before relaunch.
#[derive(PartialEq)]
struct Stamp {
    size: u64,
    modified: std::time::SystemTime,
    #[cfg(unix)]
    identity: (u64, u64),
    #[cfg(windows)]
    created: u64,
}

fn stamp(path: &std::path::Path) -> Option<Stamp> {
    #[cfg(unix)]
    use std::os::unix::fs::MetadataExt;
    #[cfg(windows)]
    use std::os::windows::fs::MetadataExt;
    let m = path.metadata().ok()?;
    if !m.is_file() {
        return None;
    }
    Some(Stamp {
        size: m.len(),
        modified: m.modified().ok()?,
        #[cfg(unix)]
        identity: (m.dev(), m.ino()),
        #[cfg(windows)]
        created: m.creation_time(),
    })
}

fn launcher() -> (&'static std::path::Path, &'static str) {
    use std::{path::PathBuf, sync::OnceLock};
    static AT_START: OnceLock<(PathBuf, Option<Stamp>)> = OnceLock::new();
    let (path, initial) = AT_START.get_or_init(|| {
        let exe = env::current_exe().unwrap_or_default();
        let initial = stamp(&exe);
        (exe, initial)
    });
    let now = stamp(path);
    let state = if now.is_none() {
        "unavailable"
    } else if &now != initial {
        "changed; restart the MCP server"
    } else {
        "available"
    };
    (path, state)
}

fn status(dir: Option<&str>) -> serde_json::Value {
    let cwd = env::current_dir().unwrap_or_default();
    let (exe, state) = launcher();
    let work = dir
        .filter(|d| !d.is_empty())
        .map(std::path::Path::new)
        .unwrap_or(&cwd);
    let os = match env::consts::OS {
        "macos" => "darwin",
        x => x,
    };
    let arch = match env::consts::ARCH {
        "x86_64" => "amd64",
        "aarch64" => "arm64",
        x => x,
    };
    let wd = if !work.is_absolute() {
        "absolute path required"
    } else if work.is_dir() {
        "available"
    } else if work.is_file() {
        "not a directory"
    } else {
        "unavailable"
    };
    serde_json::json!({"version": VERSION,"platform": format!("{os}/{arch}"),
        "executable":exe,"launcher":state,"server_cwd":cwd,"working_directory":wd})
}

fn timeout_error() -> i32 {
    eprintln!("taxfree: time limit reached, ending process tree");
    124
}

fn main() {
    let args: std::result::Result<Vec<String>, _> =
        env::args_os().skip(1).map(|s| s.into_string()).collect();
    let Ok(args) = args else {
        eprintln!("taxfree: invalid Unicode argument");
        process::exit(2)
    };
    let code = run(&args).unwrap_or_else(|e| {
        eprintln!("taxfree: {e}");
        125
    });
    process::exit(code)
}

#[test]
fn deadlines() {
    assert_eq!(duration("1m2.5s"), Some(Duration::from_millis(62500)));
    for s in ["1", "0", "0s", "24h1ms", "-1h", "NaNs", ""] {
        assert_eq!(duration(s), None)
    }
}
