use super::{Result, nonce, timeout_error};

/// A tool can leave a pipe open by moving a descendant to another session.
/// After the supervisor exits, give buffered output two seconds to drain.
/// Report an incomplete log as an error instead of parking a reader forever.
pub struct Pipe<T>(pub T, pub std::sync::Arc<std::sync::OnceLock<Instant>>);

impl<T: io::Read + std::os::fd::AsRawFd> io::Read for Pipe<T> {
    fn read(&mut self, buf: &mut [u8]) -> io::Result<usize> {
        let mut fd = libc::pollfd {
            fd: self.0.as_raw_fd(),
            events: libc::POLLIN,
            revents: 0,
        };
        loop {
            if self
                .1
                .get()
                .is_some_and(|t| t.elapsed() >= Duration::from_secs(2))
            {
                return Err(io::Error::new(
                    io::ErrorKind::TimedOut,
                    "pipe still open after launcher exit",
                ));
            }
            // This is the only reader. The owned descriptor stays valid through poll.
            match unsafe { libc::poll(&mut fd, 1, 100) } {
                -1 => return Err(io::Error::last_os_error()),
                0 => continue,
                _ => return self.0.read(buf),
            }
        }
    }
}
use std::{
    env, fs, io,
    os::unix::{
        fs::{DirBuilderExt, PermissionsExt},
        process::{CommandExt, ExitStatusExt},
    },
    path::PathBuf,
    process::Command,
    sync::atomic::{AtomicI32, Ordering},
    thread,
    time::{Duration, Instant},
};

const HIDDEN: &[&str] = &[
    "DISPLAY",
    "XAUTHORITY",
    "WAYLAND_DISPLAY",
    "WAYLAND_SOCKET",
    "MIR_SOCKET",
    "XDG_ACTIVATION_TOKEN",
    "DESKTOP_STARTUP_ID",
    "DBUS_STARTER_ADDRESS",
    "DBUS_STARTER_BUS_TYPE",
    "SESSION_MANAGER",
];

#[cfg(target_os = "macos")]
fn command(name: &str) -> Result<Command> {
    let program = if name.contains('/') {
        PathBuf::from(name)
    } else {
        env::split_paths(&env::var_os("PATH").unwrap_or_default())
            .map(|p| p.join(name))
            .find(|p| {
                p.is_file()
                    && p.metadata()
                        .is_ok_and(|m| m.permissions().mode() & 0o111 != 0)
            })
            .ok_or("command not found")?
    };
    if !program.is_file() {
        return Err("missing command".into());
    }
    let mut cmd = Command::new("/usr/bin/sandbox-exec");
    cmd.arg("-p")
        .arg(
            r#"(version 1)
        (allow default)
        (deny mach-lookup
            (global-name "com.apple.windowserver.active")
            (global-name "com.apple.windowserver")
            (global-name "com.apple.coreservices.launchservicesd"))
        (deny process-exec (literal "/usr/bin/open") (literal "/usr/bin/osascript"))"#,
        )
        .arg(std::path::absolute(program)?);
    Ok(cmd)
}

#[cfg(not(target_os = "macos"))]
fn command(name: &str) -> Result<Command> {
    Ok(Command::new(name))
}

static INTERRUPT: AtomicI32 = AtomicI32::new(0);
extern "C" fn interrupt(sig: libc::c_int) {
    INTERRUPT.store(sig, Ordering::Relaxed)
}

struct Runtime(PathBuf);
impl Drop for Runtime {
    fn drop(&mut self) {
        let _ = fs::remove_dir_all(&self.0);
    }
}

pub fn launch(argv: &[String], timeout: Duration) -> Result<i32> {
    let mut cmd = command(&argv[0])?;
    for &var in HIDDEN {
        cmd.env_remove(var);
    }
    let path = std::path::absolute(env::temp_dir())?.join(format!("taxfree-{}", nonce()?));
    fs::DirBuilder::new().mode(0o700).create(&path)?;
    let dir = Runtime(path);
    cmd.args(&argv[1..])
        .env("XDG_RUNTIME_DIR", &dir.0)
        .env("BROWSER", "/usr/bin/false")
        .env("DBUS_SESSION_BUS_ADDRESS", "unix:path=/dev/null");
    // A standalone supervisor handles one child only. The handler performs
    // just an atomic store. exec resets caught signals in the target.
    unsafe {
        for sig in [libc::SIGINT, libc::SIGTERM, libc::SIGHUP] {
            if libc::signal(sig, interrupt as *const () as libc::sighandler_t) == libc::SIG_ERR {
                return Err(io::Error::last_os_error().into());
            }
        }
        cmd.pre_exec(|| {
            if libc::setsid() == -1 {
                Err(io::Error::last_os_error())
            } else {
                Ok(())
            }
        });
    }
    let mut child = cmd.spawn()?;
    let group = -(child.id() as i32);
    let start = Instant::now();
    let result = loop {
        match child.try_wait() {
            Ok(Some(status)) => {
                break Ok(status
                    .code()
                    .unwrap_or_else(|| 128 + status.signal().unwrap_or(0)));
            }
            Err(e) => break Err(e.into()),
            Ok(None) => {}
        }
        let sig = INTERRUPT.load(Ordering::Relaxed);
        if sig != 0 {
            break Ok(128 + sig);
        }
        if start.elapsed() >= timeout {
            break Ok(timeout_error());
        }
        thread::sleep(
            timeout
                .saturating_sub(start.elapsed())
                .min(Duration::from_millis(10)),
        );
    };
    unsafe {
        libc::kill(group, libc::SIGKILL);
    }
    child.wait()?;
    result
}

pub fn check(_: bool) -> Result<i32> {
    let this = env::current_exe()?
        .into_os_string()
        .into_string()
        .map_err(|_| "invalid path")?;
    launch(
        &[this, "--probe-child".into(), "quiet".into(), "unix".into()],
        Duration::from_secs(15),
    )
}
pub fn probe(_: &str, _: &str) -> Result<i32> {
    if unsafe { libc::getsid(0) != libc::getpid() }
        || HIDDEN.iter().any(|k| env::var_os(k).is_some())
        || env::var("DBUS_SESSION_BUS_ADDRESS")? != "unix:path=/dev/null"
        || fs::metadata(env::var("XDG_RUNTIME_DIR")?)?
            .permissions()
            .mode()
            & 0o777
            != 0o700
    {
        return Err("invalid headless environment".into());
    }
    #[cfg(target_os = "macos")]
    if !matches!(Command::new("/usr/bin/open").output(),Err(e) if e.kind()==io::ErrorKind::PermissionDenied)
    {
        return Err("sandbox did not deny open".into());
    }
    println!("session=private display=detached runtime=private");
    Ok(0)
}
