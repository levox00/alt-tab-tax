//! Exercise the real launcher with three processes on the same private desktop.
#![cfg(windows)]

use std::{
    env, fs,
    mem::size_of_val,
    os::windows::{
        io::{AsRawHandle, FromRawHandle, OwnedHandle},
        process::CommandExt,
    },
    path::Path,
    process::{self, Command},
    thread,
    time::{Duration, Instant},
};
use windows_sys::Win32::{
    Foundation::{WAIT_OBJECT_0, WAIT_TIMEOUT},
    System::{
        StationsAndDesktops::{GetThreadDesktop, GetUserObjectInformationW, UOI_NAME},
        Threading::{
            CREATE_NO_WINDOW, GetCurrentThreadId, OpenProcess, PROCESS_SYNCHRONIZE,
            WaitForSingleObject,
        },
    },
};

fn desktop() -> String {
    let mut name = [0u16; 512];
    let mut size = 0;
    // The thread owns this desktop. The buffer remains valid for the call.
    let ok = unsafe {
        GetUserObjectInformationW(
            GetThreadDesktop(GetCurrentThreadId()),
            UOI_NAME,
            name.as_mut_ptr().cast(),
            size_of_val(&name) as u32,
            &mut size,
        )
    };
    assert_ne!(ok, 0);
    String::from_utf16(&name[..name.iter().position(|&w| w == 0).unwrap()]).unwrap()
}

const ROLE: &str = "TAXFREE_TREE_TEST_ROLE";

#[test]
#[ignore = "only launched inside a test job"]
fn descendant() {
    let role = env::var(ROLE).unwrap();
    let next = match role.as_str() {
        "root" => Some("child"),
        "child" => Some("grandchild"),
        "grandchild" => None,
        _ => panic!("invalid role"),
    };
    let temp = format!("{role}.tmp");
    fs::write(&temp, format!("{} {}", process::id(), desktop())).unwrap();
    fs::rename(temp, &role).unwrap();
    let mut nested = next.map(|role| {
        Command::new(env::current_exe().unwrap())
            .args(["--ignored", "--exact", "descendant"])
            .env(ROLE, role)
            .creation_flags(CREATE_NO_WINDOW)
            .spawn()
            .unwrap()
    });
    let start = Instant::now();
    while start.elapsed() < Duration::from_secs(20) {
        if role == "root" && Path::new("release").exists() {
            return;
        }
        thread::sleep(Duration::from_millis(15));
    }
    if let Some(child) = nested.as_mut() {
        let _ = child.kill();
        let _ = child.wait();
    }
    panic!("process outlived its job");
}

fn verify(timeout: bool) {
    let dir = env::temp_dir().join(format!("taxfree tree {} {timeout}", process::id()));
    fs::create_dir(&dir).unwrap();
    let mut launcher = Command::new(env!("CARGO_BIN_EXE_taxfree"))
        .args(["--timeout", if timeout { "5s" } else { "12s" }, "--"])
        .arg(env::current_exe().unwrap())
        .args(["--ignored", "--exact", "descendant"])
        .env(ROLE, "root")
        .current_dir(&dir)
        .creation_flags(CREATE_NO_WINDOW)
        .spawn()
        .unwrap();
    let mut processes = Vec::new();
    let mut private = String::new();
    let start = Instant::now();
    for role in ["root", "child", "grandchild"] {
        let file = dir.join(role);
        while !file.exists() {
            assert!(start.elapsed() < Duration::from_secs(8), "missing {role}");
            thread::sleep(Duration::from_millis(15));
        }
        let info = fs::read_to_string(file).unwrap();
        let (pid, name) = info.split_once(' ').unwrap();
        if role == "root" {
            assert!(name.starts_with("isolated-"));
            assert_ne!(name, desktop());
            private = name.to_owned();
        }
        assert_eq!(name, private);
        // Keep real process handles so PID reuse cannot mask leaks.
        let raw = unsafe { OpenProcess(PROCESS_SYNCHRONIZE, 0, pid.parse().unwrap()) };
        assert!(!raw.is_null());
        let handle = unsafe { OwnedHandle::from_raw_handle(raw) };
        assert_eq!(
            unsafe { WaitForSingleObject(handle.as_raw_handle(), 0) },
            WAIT_TIMEOUT
        );
        processes.push(handle);
    }
    if !timeout {
        fs::write(dir.join("release"), b"").unwrap();
    }
    assert_eq!(
        launcher.wait().unwrap().code(),
        Some(if timeout { 124 } else { 0 })
    );
    for handle in processes {
        assert_eq!(
            unsafe { WaitForSingleObject(handle.as_raw_handle(), 3000) },
            WAIT_OBJECT_0
        );
    }
    fs::remove_dir_all(dir).unwrap();
}

#[test]
fn normal_exit_cleans_up_descendants() {
    verify(false);
}

#[test]
fn timeout_cleans_up_descendants() {
    verify(true);
}
