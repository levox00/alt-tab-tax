//! Streaming log previews. An unlimited child stream never implies an
//! unlimited allocation. Raw history is a separate, explicit opt-in.
use std::{
    io::{self, Read},
    path::Path,
    sync::Arc,
};

pub const MAX: usize = 65536;
const SMART: usize = 8192;
const SAVED: usize = 4 * 1024 * 1024;
const LINE: usize = 32768;

#[derive(Clone, Copy, PartialEq, Debug)]
pub enum Profile {
    Plain,
    Generic,
    Go,
    Cargo,
    Js,
    Python,
    Git,
}

fn name(path: &str) -> String {
    let base = Path::new(path)
        .file_name()
        .unwrap_or_default()
        .to_string_lossy()
        .to_ascii_lowercase();
    for suffix in [".exe", ".cmd", ".bat"] {
        if let Some(s) = base.strip_suffix(suffix) {
            return s.into();
        }
    }
    base
}

pub fn detect(program: &str, mut args: &[String], mode: &str) -> Profile {
    use Profile::*;
    if mode == "raw" {
        return Plain;
    }
    let mut tool = name(program);
    let at = |i: usize| args.get(i).map(String::as_str).unwrap_or("");
    if tool == "node" && name(at(0)) == "npm-cli.js" {
        tool = "npm".into();
        args = &args[1..]
    } else if matches!(tool.as_str(), "python" | "python3" | "py")
        && at(0) == "-m"
        && args.len() > 1
    {
        tool = at(1).into();
        args = &args[2..]
    }
    if args.iter().any(|a| {
        a.contains("json")
            || a.starts_with("--porcelain")
            || a.starts_with("--format")
            || a.starts_with("--message-format")
            || a.starts_with("--reporter")
            || matches!(a.as_str(), "-z" | "--diff" | "--tap")
    }) {
        return Plain;
    }
    let sub = args.first().map(String::as_str).unwrap_or("");
    match (tool.as_str(), sub) {
        ("go", "test" | "build" | "vet") => Go,
        ("cargo", "build" | "check" | "test" | "bench" | "clippy") => Cargo,
        ("npm" | "pnpm" | "bun" | "yarn", "install" | "ci" | "test" | "build" | "lint")
        | ("vitest" | "jest", _) => Js,
        ("npm" | "pnpm" | "bun" | "yarn", "run" | "run-script")
            if matches!(
                args.get(1).map(String::as_str),
                Some("test" | "build" | "lint")
            ) =>
        {
            Js
        }
        ("pytest" | "pytest3" | "unittest", _) => Python,
        ("git", "fetch" | "push" | "pull" | "clone") => Git,
        _ if mode == "smart" => Generic,
        _ => Plain,
    }
}

fn starts(s: &str, choices: &[&str]) -> bool {
    choices.iter().any(|x| s.starts_with(x))
}

fn routine(p: Profile, s: &str) -> bool {
    match p {
        Profile::Go => {
            starts(s, &["ok  \t", "ok \t", "--- PASS: ", "go: downloading "])
                || s.starts_with("?  ") && s.ends_with("[no test files]")
        }
        Profile::Js | Profile::Generic => starts(s, &["PASS ", "✓ ", "✔ "]),
        Profile::Cargo => {
            starts(
                s,
                &["Compiling ", "Checking ", "Downloading ", "Downloaded "],
            ) || s.starts_with("test ") && s.ends_with(" ... ok")
        }
        Profile::Python => {
            s.ends_with(" ... ok")
                || s.contains("::") && (s.ends_with(" PASSED") || s.contains(" PASSED ["))
        }
        Profile::Git => {
            s.contains('%')
                && starts(
                    s.trim_start_matches("remote: "),
                    &[
                        "Receiving objects: ",
                        "Counting objects: ",
                        "Compressing objects: ",
                        "Resolving deltas: ",
                        "Updating files: ",
                    ],
                )
        }
        Profile::Plain => false,
    }
}

fn diagnostic(s: &str) -> bool {
    starts(s, &["at ", "File \"", "× ", "--> "])
        || s.split(|c: char| !c.is_alphanumeric()).any(|word| {
            [
                "error",
                "fatal",
                "panic",
                "fail",
                "failed",
                "failure",
                "traceback",
                "exception",
                "assertionerror",
                "warning",
                "warn",
                "denied",
                "err",
            ]
            .iter()
            .any(|w| word.eq_ignore_ascii_case(w))
        })
        || s.as_bytes()
            .windows(3)
            .any(|w| w[0] == b':' && w[1].is_ascii_digit() && w[2] == b':')
}

fn without_colors(s: &str) -> std::borrow::Cow<'_, str> {
    if !s.contains("\x1b[") {
        return s.into();
    }
    let mut result = String::new();
    let mut rest = s;
    while let Some((head, tail)) = rest.split_once("\x1b[") {
        result.push_str(head);
        let seq = tail.trim_start_matches(|c: char| c.is_ascii_digit() || c == ';' || c == ':');
        if let Some(after) = seq.strip_prefix('m') {
            rest = after
        } else {
            result.push_str("\x1b[");
            rest = tail
        }
    }
    result.push_str(rest);
    result.into()
}

#[derive(Default)]
struct Window(Vec<u8>);
impl Window {
    fn push(&mut self, chunk: &[u8]) {
        self.0.extend_from_slice(chunk);
        if self.0.len() > MAX * 3 {
            let last = self.0.len() - MAX;
            self.0.copy_within(last.., MAX);
            self.0.truncate(MAX * 2);
        }
    }

    fn view(&self, n: usize, raw: bool) -> (String, bool) {
        let s = String::from_utf8_lossy(&self.0);
        if s.len() <= n {
            return (s.into_owned(), false);
        }
        if raw {
            return (s[..s.floor_char_boundary(n)].to_owned(), true);
        }
        if n < 32 {
            return (tail(&s, n).to_owned(), true);
        }
        let gap = "\n[...]\n";
        let a = s.floor_char_boundary((n - gap.len()) / 3);
        (
            format!("{}{}{}", &s[..a], gap, tail(&s, n - a - gap.len())),
            true,
        )
    }
}
fn tail(s: &str, n: usize) -> &str {
    &s[s.ceil_char_boundary(s.len().saturating_sub(n))..]
}

#[derive(Default)]
struct Lines {
    pending: Vec<u8>,
    skip_lf: bool,
    oversize: bool,
    data: bool,
    seen_content: bool,
    last: String,
    copies: usize,
    folded: usize,
    compact: Window,
    diagnostics: Window,
    previous: [String; 2],
    count: usize,
    after: usize,
    included: usize,
    changed: bool,
}

impl Lines {
    fn drain_runs(&mut self) {
        if self.copies > 1 {
            self.compact
                .push(format!("[repeated {} more times]\n", self.copies - 1).as_bytes())
        }
        if self.folded > 0 {
            self.compact
                .push(format!("[{} routine lines]\n", self.folded).as_bytes())
        }
        self.copies = 0;
        self.folded = 0;
    }
    fn observe(&mut self, line: &str, hit: bool) {
        if hit || self.after > 0 {
            let from = if hit {
                self.after = 4;
                self.count.saturating_sub(2).max(self.included)
            } else {
                self.count
            };
            if from > self.included {
                self.diagnostics.push(b"[...]\n")
            }
            for i in from..self.count {
                self.diagnostics.push(self.previous[i % 2].as_bytes());
                self.diagnostics.push(b"\n")
            }
            self.diagnostics.push(line.as_bytes());
            self.diagnostics.push(b"\n");
            self.included = self.count + 1;
            self.after -= 1;
        }
        let slot = &mut self.previous[self.count % 2];
        slot.clear();
        slot.push_str(line);
        self.count += 1;
    }
    fn finish_line(&mut self, p: Profile, redraw: bool) {
        let mut bytes = std::mem::take(&mut self.pending);
        if self.oversize {
            self.oversize = false;
            if !self.seen_content {
                self.data = true;
                return;
            }
            bytes.clear();
            bytes.extend_from_slice(b"[oversized line omitted]");
            self.changed = true;
        }
        let raw = String::from_utf8_lossy(&bytes);
        let line = without_colors(&raw);
        let s = line.trim();
        if s.contains('\0')
            || !self.seen_content
                && (s.starts_with('{')
                    || s.starts_with("diff --git ")
                    || s.strip_prefix('[').is_some_and(|r| {
                        matches!(
                            r.trim_start().chars().next(),
                            None | Some('0'..='9' | '"' | '{' | '[' | ']' | '-')
                        )
                    }))
        {
            self.data = true;
            return;
        }
        self.seen_content |= !s.is_empty();
        if self.copies > 0 && self.last == line {
            self.changed = true;
            self.copies += 1;
        } else {
            let hit = diagnostic(s);
            self.observe(&line, hit);
            let progress = redraw
                && s.split_once('%')
                    .is_some_and(|(v, _)| v.parse::<u8>().is_ok_and(|n| n <= 100));
            if !hit && (progress || routine(p, s)) {
                if self.copies > 0 {
                    self.drain_runs()
                }
                self.folded += 1;
                self.changed = true;
            } else {
                self.drain_runs();
                self.last.clear();
                self.last.push_str(&line);
                self.copies = 1;
                self.compact.push(line.as_bytes());
                self.compact.push(b"\n");
            }
        }
        bytes.clear();
        self.pending = bytes;
    }

    fn feed(&mut self, p: Profile, b: &[u8]) {
        for &c in b {
            if self.data {
                return;
            }
            if self.skip_lf {
                self.skip_lf = false;
                self.finish_line(p, c != b'\n');
                if c == b'\n' {
                    continue;
                }
            }
            match c {
                b'\r' => self.skip_lf = true,
                b'\n' => self.finish_line(p, false),
                _ if self.pending.len() < LINE => self.pending.push(c),
                _ => self.oversize = true,
            }
        }
    }
}

#[derive(Default)]
pub struct Capture {
    raw: Window,
    lines: Option<Lines>,
    pub saved: Option<Arc<str>>,
}

impl Capture {
    pub fn read(mut pipe: impl Read, p: Profile, retain: bool) -> io::Result<Self> {
        let mut view = Self::default();
        if p != Profile::Plain {
            view.lines = Some(Lines::default())
        }
        let mut saved = retain.then(Vec::new);
        let mut chunk = [0; 8192];
        loop {
            let size = match pipe.read(&mut chunk) {
                Ok(0) => break,
                Ok(n) => n,
                Err(e) if e.kind() == io::ErrorKind::Interrupted => continue,
                Err(e) => return Err(e),
            };
            let b = &chunk[..size];
            view.raw.push(b);
            if let Some(lines) = &mut view.lines {
                lines.feed(p, b);
                if lines.data {
                    view.lines = None
                }
            }
            if let Some(buf) = &mut saved {
                if buf.len() + size > SAVED {
                    saved = None
                } else {
                    buf.extend_from_slice(b)
                }
            }
        }
        if let Some(lines) = &mut view.lines {
            if lines.skip_lf || !lines.pending.is_empty() {
                lines.finish_line(p, lines.skip_lf)
            }
            lines.drain_runs();
            if lines.data {
                view.lines = None
            }
        }
        view.saved = saved.and_then(|s| String::from_utf8(s).ok()).map(Arc::from);
        Ok(view)
    }
    fn preview(&self, n: usize, mode: &str) -> (String, bool) {
        let Some(lines) = &self.lines else {
            return self.raw.view(n, mode == "raw");
        };
        if mode != "smart" && self.raw.0.len() <= 1024.min(n) {
            return self.raw.view(n, false);
        }
        let compact = lines.changed && lines.compact.0.len() < self.raw.0.len();
        if compact && lines.compact.0.len() <= n {
            return (lines.compact.view(n, false).0, true);
        }
        if self.raw.0.len() > n && !lines.diagnostics.0.is_empty() && n >= 64 {
            let tail_size = 768.min(n / 4);
            let excerpt = lines.diagnostics.view(n - 6 - tail_size, false).0;
            let raw = String::from_utf8_lossy(&self.raw.0);
            return (format!("{}[...]\n{}", excerpt, tail(&raw, tail_size)), true);
        }
        if compact && self.raw.0.len() > n {
            return (lines.compact.view(n, false).0, true);
        }
        self.raw.view(n, false)
    }

    pub fn delta(&mut self, old: &str, now: &str) {
        self.lines = None;
        self.raw.0.clear();
        if old == now {
            if !now.is_empty() {
                self.raw.push(b"[unchanged]\n")
            }
            return;
        }
        let (mut a, mut b) = (old, now);
        let mut start = 1;
        while let (Some(x), Some(y)) = (
            a.split_inclusive('\n').next(),
            b.split_inclusive('\n').next(),
        ) {
            if x != y {
                break;
            }
            a = &a[x.len()..];
            b = &b[y.len()..];
            start += 1;
        }
        while let (Some(x), Some(y)) = (
            a.split_inclusive('\n').next_back(),
            b.split_inclusive('\n').next_back(),
        ) {
            if x != y {
                break;
            }
            a = &a[..a.len() - x.len()];
            b = &b[..b.len() - y.len()];
        }
        self.raw.push(
            format!(
                "[from line {start}: replaced {} bytes with {}]\n",
                a.len(),
                b.len()
            )
            .as_bytes(),
        );
        for chunk in b.as_bytes().chunks(8192) {
            self.raw.push(chunk)
        }
    }
}

pub fn previews(a: &Capture, b: &Capture, mode: &str, budget: usize) -> [(String, bool); 2] {
    let view = |c: &Capture| {
        c.preview(
            if budget == 0 && c.lines.is_some() {
                SMART
            } else {
                MAX
            },
            mode,
        )
    };
    let first = view(a);
    let second = view(b);
    if budget == 0 || first.0.len() + second.0.len() <= budget {
        return [first, second];
    }
    let n = (budget / 2)
        .min(first.0.len())
        .max(budget.saturating_sub(second.0.len()));
    [a.preview(n, mode), b.preview(budget - n, mode)]
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn command_profiles() {
        use Profile::*;
        for (command, expected, sample) in [
            ("go.exe test ./...", Go, "ok  \tfoo/bar"),
            ("cargo test --locked", Cargo, "test check_123 ... ok"),
            ("node npm-cli.js run build", Js, "PASS tests/one.js"),
            ("npm test", Js, "✓ spec"),
            (
                "python3 -m pytest",
                Python,
                "test_x.py::test_pass PASSED [ 89%]",
            ),
            ("git fetch", Git, "Receiving objects: 80%"),
            ("git diff", Plain, ""),
            ("git status --porcelain", Plain, ""),
            ("go test -json", Plain, ""),
            ("cargo check --message-format=json", Plain, ""),
            ("node app.js", Plain, ""),
            ("cmd.exe /c npm test", Plain, ""),
        ] {
            let mut parts = command.split_whitespace();
            let exe = parts.next().unwrap();
            let args = parts.map(String::from).collect::<Vec<_>>();
            assert_eq!(detect(exe, &args, "auto"), expected, "{command}");
            assert_eq!(detect(exe, &args, "raw"), Plain);
            assert!(sample.is_empty() || routine(expected, sample), "{sample}");
        }
    }

    #[test]
    fn data_survives_leading_whitespace() {
        for start in ["\n {\"hello\":1}\n", "\r\n[1,2,3]\n", "diff --git a b\n"] {
            let text = format!("{start}{}", "PASS data\n".repeat(200));
            let c = Capture::read(text.as_bytes(), Profile::Js, false).unwrap();
            assert_eq!(c.preview(MAX, "auto"), (text, false));
        }
    }

    #[test]
    fn budget_is_shared_across_utf8_streams() {
        let input = "🎮".repeat(10000);
        let full = Capture::read(input.as_bytes(), Profile::Plain, false).unwrap();
        let short = Capture::read(&b"abc"[..], Profile::Plain, false).unwrap();
        for (out, err) in [(&full, &short), (&short, &full), (&full, &full)] {
            let [(a, _), (b, _)] = previews(out, err, "raw", 513);
            assert!((507..=513).contains(&(a.len() + b.len())));
            assert!(!a.contains('�') && !b.contains('�'));
        }
    }

    #[test]
    fn large_log() {
        let text = format!(
            "{}cart.ts:82 expected 19.99, received 24.99\n{}Tests: 1 failed, 9999 passed\n",
            "PASS case\n".repeat(5000),
            "PASS case\n".repeat(4999)
        );
        let c = Capture::read(text.as_bytes(), Profile::Js, false).unwrap();
        let (view, cut) = c.preview(8192, "auto");
        assert!(cut && view.contains("cart.ts:82") && view.len() < 150 && c.saved.is_none());
    }

    #[test]
    fn changed_span_preserves_terminators() {
        for (old, new, expected) in [
            (
                "before\nfoo\nafter\n",
                "before\nbar\nafter\n",
                "[from line 2: replaced 4 bytes with 4]\nbar\n",
            ),
            (
                "one\ntwo\n",
                "one\n",
                "[from line 2: replaced 4 bytes with 0]\n",
            ),
            (
                "one",
                "one\n",
                "[from line 1: replaced 3 bytes with 4]\none\n",
            ),
            (
                "foo\n",
                "a\nfoo\n",
                "[from line 1: replaced 0 bytes with 2]\na\n",
            ),
        ] {
            let mut view = Capture::default();
            view.delta(old, new);
            assert_eq!(view.preview(MAX, "auto").0, expected)
        }
    }

    #[test]
    fn ansi_and_split_progress() {
        let text = format!(
            "10% done\r20% done\r{}100% done",
            "\x1b[33mwarning: 失敗 🎮\x1b[0m\r\n".repeat(500)
        );
        let view = Capture::read(text.as_bytes(), Profile::Generic, false).unwrap();
        assert_eq!(
            view.preview(1024, "smart").0,
            "[2 routine lines]\nwarning: 失敗 🎮\n[repeated 499 more times]\n100% done\n"
        );
    }

    #[test]
    fn diagnostic_survives_compact_overflow() {
        let mut lines = String::new();
        for n in 0..30000 {
            if n == 12000 {
                lines.push_str("config.toml\nerror: bad value\n  expected number\n")
            }
            lines.push_str(&format!("unique line {n}\n"));
        }
        let view = Capture::read(lines.as_bytes(), Profile::Go, false).unwrap();
        let (s, cut) = view.preview(512, "auto");
        assert!(
            cut && s.len() <= 512
                && s.contains("config.toml\nerror: bad value\n  expected number\n")
        );
    }
    #[test]
    fn bounded() {
        let s = "🎮".repeat(1200000);
        let c = Capture::read(s.as_bytes(), Profile::Plain, true).unwrap();
        assert!(c.saved.is_none() && c.raw.0.len() <= 3 * MAX);
        for n in [0, 1, 7, 32, 55, 4095, 65536] {
            let text = c.preview(n, "auto").0;
            assert!(text.len() <= n && !text.contains('�'));
        }
    }
}
