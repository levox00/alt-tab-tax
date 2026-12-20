//! Windows holds the desktop and kill-on-close job until the root exits.
//! Assign the job and the three inherited handles atomically at process creation.
use super::{Result, nonce, timeout_error};
use std::{
    env,
    fs::OpenOptions,
    io,
    mem::{size_of, size_of_val},
    os::windows::io::AsRawHandle,
    path::{Path, PathBuf},
    ptr::{null, null_mut},
    time::{Duration, Instant},
};
use windows_sys::Win32::{
    Foundation::*,
    System::{Console::*, JobObjects::*, StationsAndDesktops::*, Threading::*},
    UI::WindowsAndMessaging::*,
};

struct Handle(HANDLE);
impl Handle {
    fn new(raw: HANDLE) -> io::Result<Self> {
        if raw.is_null() || raw == INVALID_HANDLE_VALUE {
            Err(io::Error::last_os_error())
        } else {
            Ok(Self(raw))
        }
    }
}

impl Drop for Handle {
    fn drop(&mut self) {
        unsafe {
            CloseHandle(self.0);
        }
    }
}

struct Desktop(HDESK);
impl Drop for Desktop {
    fn drop(&mut self) {
        unsafe {
            CloseDesktop(self.0);
        }
    }
}

struct Attributes(Vec<usize>);
impl Attributes {
    fn new() -> Result<Self> {
        let mut size = 0;
        unsafe {
            InitializeProcThreadAttributeList(null_mut(), 2, 0, &mut size);
        }
        if size == 0 {
            return Err(io::Error::last_os_error().into());
        }
        let mut buf = vec![0usize; size.div_ceil(size_of::<usize>())];
        check_ok(unsafe {
            InitializeProcThreadAttributeList(buf.as_mut_ptr().cast(), 2, 0, &mut size)
        })?;
        Ok(Self(buf))
    }
    // Values must stay alive and unmoved through CreateProcessW and list deletion.
    fn attach(&mut self, key: u32, values: &[HANDLE]) -> io::Result<()> {
        check_ok(unsafe {
            UpdateProcThreadAttribute(
                self.0.as_mut_ptr().cast(),
                0,
                key as usize,
                values.as_ptr().cast(),
                size_of_val(values),
                null_mut(),
                null(),
            )
        })
    }
}
impl Drop for Attributes {
    fn drop(&mut self) {
        unsafe { DeleteProcThreadAttributeList(self.0.as_mut_ptr().cast()) }
    }
}

fn check_ok(ok: i32) -> io::Result<()> {
    if ok == 0 {
        Err(io::Error::last_os_error())
    } else {
        Ok(())
    }
}

fn wide(s: &str) -> Vec<u16> {
    s.encode_utf16().chain([0]).collect()
}

// Duplicate only pipes/files. Console or missing endpoints become NUL.
fn stream(which: u32) -> Result<Handle> {
    let mut source = unsafe { GetStdHandle(which) };
    let nul;
    let mut mode = 0;
    if source.is_null()
        || source == INVALID_HANDLE_VALUE
        || unsafe { GetConsoleMode(source, &mut mode) } != 0
    {
        nul = OpenOptions::new().read(true).write(true).open("NUL")?;
        source = nul.as_raw_handle();
    }
    let mut target = null_mut();
    let this = unsafe { GetCurrentProcess() };
    check_ok(unsafe {
        DuplicateHandle(this, source, this, &mut target, 0, 1, DUPLICATE_SAME_ACCESS)
    })?;
    Ok(Handle::new(target)?)
}

fn executable(s: &str) -> Result<PathBuf> {
    let mut p = PathBuf::from(s);
    if p.extension().is_none() {
        p.set_extension("exe");
    }
    if !p.extension().is_some_and(|e| e.eq_ignore_ascii_case("exe")) {
        return Err("expected a Windows .exe, pass the interpreter explicitly".into());
    }
    if p.components().count() > 1 {
        let abs = std::path::absolute(p)?;
        if abs.is_file() {
            return Ok(abs);
        }
    } else {
        for dir in
            env::split_paths(&env::var_os("PATH").unwrap_or_default()).filter(|p| p.is_absolute())
        {
            let candidate = dir.join(&p);
            if candidate.is_file() {
                return Ok(candidate);
            }
        }
    }
    Err(format!("executable not found: {s}").into())
}

fn quote(s: &str) -> String {
    let mut result = String::from("\"");
    let mut slashes = 0;
    for c in s.chars() {
        if c == '\\' {
            slashes += 1;
            continue;
        }
        let n = if c == '"' { slashes * 2 + 1 } else { slashes };
        result.extend(std::iter::repeat_n('\\', n));
        result.push(c);
        slashes = 0;
    }
    result.extend(std::iter::repeat_n('\\', slashes * 2));
    result.push('"');
    result
}

fn command(app: &str, args: &[String]) -> Result<String> {
    let mut line = quote(app);
    if Path::new(app)
        .file_name()
        .is_some_and(|n| n.eq_ignore_ascii_case("cmd.exe"))
    {
        if let [d, s, c, script] = args
            && d.eq_ignore_ascii_case("/d")
            && s.eq_ignore_ascii_case("/s")
            && c.eq_ignore_ascii_case("/c")
        {
            return Ok(format!("{line} /d /s /c \"{script}\""));
        }
        return Err("cmd.exe needs /d /s /c and a single trusted command".into());
    }
    for arg in args {
        line.push(' ');
        line.push_str(&quote(arg))
    }
    Ok(line)
}

pub fn launch(argv: &[String], timeout: Duration) -> Result<i32> {
    supervised(argv, timeout, false)
}

fn supervised(argv: &[String], timeout: Duration, observe: bool) -> Result<i32> {
    let path = executable(&argv[0])?;
    let app = path.to_str().ok_or("executable path is not Unicode")?;
    let mut line = wide(&command(app, &argv[1..])?);
    let mut name = wide(&format!("isolated-{}", nonce()?));
    let desk = unsafe {
        CreateDesktopW(
            name.as_ptr(),
            null(),
            null(),
            0,
            DESKTOP_CREATEWINDOW,
            null(),
        )
    };
    if desk.is_null() {
        return Err(io::Error::last_os_error().into());
    }
    let _desktop = Desktop(desk);
    let job = Handle::new(unsafe { CreateJobObjectW(null(), null()) })?;
    let mut limits = JOBOBJECT_EXTENDED_LIMIT_INFORMATION::default();
    limits.BasicLimitInformation.LimitFlags = JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE;
    check_ok(unsafe {
        SetInformationJobObject(
            job.0,
            JobObjectExtendedLimitInformation,
            (&limits as *const JOBOBJECT_EXTENDED_LIMIT_INFORMATION).cast(),
            size_of_val(&limits) as u32,
        )
    })?;
    let input = stream(STD_INPUT_HANDLE)?;
    let output = stream(STD_OUTPUT_HANDLE)?;
    let error = stream(STD_ERROR_HANDLE)?;
    let handles = [input.0, output.0, error.0];
    let jobs = [job.0];
    let mut attrs = Attributes::new()?;
    attrs.attach(PROC_THREAD_ATTRIBUTE_JOB_LIST, &jobs)?;
    attrs.attach(PROC_THREAD_ATTRIBUTE_HANDLE_LIST, &handles)?;
    let mut startup = STARTUPINFOEXW::default();
    startup.StartupInfo.cb = size_of_val(&startup) as u32;
    startup.StartupInfo.lpDesktop = name.as_mut_ptr();
    startup.StartupInfo.dwFlags = STARTF_USESTDHANDLES | STARTF_USESHOWWINDOW;
    startup.StartupInfo.wShowWindow = SW_HIDE as u16;
    startup.StartupInfo.hStdInput = input.0;
    startup.StartupInfo.hStdOutput = output.0;
    startup.StartupInfo.hStdError = error.0;
    startup.lpAttributeList = attrs.0.as_mut_ptr().cast();
    let mut info = PROCESS_INFORMATION::default();
    let initial = if observe {
        unsafe { GetForegroundWindow() }
    } else {
        null_mut()
    };
    if observe && initial.is_null() {
        return Err("no foreground window".into());
    }
    // No inherited desktop handles. All pointed-to storage outlives this call.
    check_ok(unsafe {
        CreateProcessW(
            wide(app).as_ptr(),
            line.as_mut_ptr(),
            null(),
            null(),
            1,
            EXTENDED_STARTUPINFO_PRESENT | CREATE_NO_WINDOW,
            null(),
            null(),
            &startup.StartupInfo,
            &mut info,
        )
    })?;
    let child = Handle::new(info.hProcess)?;
    let _thread = Handle::new(info.hThread)?;
    let start = Instant::now();
    let mut changes = 0;
    loop {
        let remaining = timeout.saturating_sub(start.elapsed()).as_millis().max(1) as u32;
        let result = unsafe {
            WaitForSingleObject(child.0, if observe { remaining.min(2) } else { remaining })
        };
        if observe && unsafe { GetForegroundWindow() } != initial {
            changes += 1
        }
        match result {
            WAIT_OBJECT_0 => break,
            WAIT_TIMEOUT if start.elapsed() >= timeout => return Ok(timeout_error()),
            WAIT_TIMEOUT => continue,
            _ => return Err(io::Error::last_os_error().into()),
        }
    }
    let mut code = 0;
    check_ok(unsafe { GetExitCodeProcess(child.0, &mut code) })?;
    if observe {
        println!("foreground_changes={changes}");
        if changes != 0 {
            return Err("foreground changed during probe".into());
        }
    }
    Ok(code as i32)
}

fn desktop_name(desk: HDESK) -> Result<String> {
    let mut buf = [0u16; 512];
    let mut len = 0;
    check_ok(unsafe {
        GetUserObjectInformationW(
            desk,
            UOI_NAME,
            buf.as_mut_ptr().cast(),
            size_of_val(&buf) as u32,
            &mut len,
        )
    })?;
    Ok(String::from_utf16(
        &buf[..buf
            .iter()
            .position(|c| *c == 0)
            .ok_or("invalid desktop name")?],
    )?)
}
fn desktops() -> Result<(String, String)> {
    let own = desktop_name(unsafe { GetThreadDesktop(GetCurrentThreadId()) })?;
    let raw = unsafe { OpenInputDesktop(0, 0, DESKTOP_READOBJECTS) };
    if raw.is_null() {
        return Err(io::Error::last_os_error().into());
    }
    let input = Desktop(raw);
    Ok((own, desktop_name(input.0)?))
}

pub fn check(interactive: bool) -> Result<i32> {
    let (own, input) = desktops()?;
    if interactive && own != input {
        return Err("use --check-quiet for unattended checks".into());
    }
    let exe = env::current_exe()?
        .into_os_string()
        .into_string()
        .map_err(|_| "invalid path")?;
    let mode = if interactive { "active" } else { "quiet" };
    supervised(
        &[exe, "--probe-child".into(), mode.into(), own],
        Duration::from_secs(15),
        interactive,
    )
}

pub fn probe(mode: &str, parent: &str) -> Result<i32> {
    let (own, input) = desktops()?;
    let id = own
        .strip_prefix("isolated-")
        .ok_or("not a private desktop")?;
    if id.len() != 32
        || !id.bytes().all(|c| c.is_ascii_hexdigit())
        || own.eq_ignore_ascii_case(parent)
        || own.eq_ignore_ascii_case(&input)
        || !unsafe { GetConsoleWindow() }.is_null()
    {
        return Err("desktop or console verification failed".into());
    }
    println!("private_desktop=true input_desktop_separate=true console_handle=0");
    if mode == "active" {
        // Manual regression probe only, after validating desktop isolation.
        unsafe {
            let hwnd = CreateWindowExW(
                0,
                wide("STATIC").as_ptr(),
                wide("Taxfree manual probe").as_ptr(),
                WS_OVERLAPPEDWINDOW,
                20,
                20,
                240,
                100,
                null_mut(),
                null_mut(),
                null_mut(),
                null(),
            );
            if hwnd.is_null() {
                return Err(io::Error::last_os_error().into());
            }
            ShowWindow(hwnd, SW_SHOW);
            ShowWindow(hwnd, SW_SHOW);
            if IsWindowVisible(hwnd) == 0 {
                DestroyWindow(hwnd);
                return Err("test window stayed hidden".into());
            }
            for _ in 0..12 {
                SetForegroundWindow(hwnd);
                std::thread::sleep(Duration::from_millis(25));
            }
            DestroyWindow(hwnd);
        }
        println!("attempts=12")
    }
    Ok(0)
}

#[test]
fn quote_windows_args() {
    assert_eq!(quote(""), "\"\"");
    assert_eq!(quote("a b\\"), "\"a b\\\\\"");
    assert_eq!(quote("a\"b"), "\"a\\\"b\"");
}
