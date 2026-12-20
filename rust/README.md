# Taxfree in Rust

The `codex/rust-rebuild` branch adds a standalone Rust launcher and stdio MCP server. The Go implementation remains available for comparison. Building this preview leaves your installed server and configuration alone.

## What stays resident

Each connected client owns its own process and log history. The idle server waits for input on stdin. It starts workers on demand, with up to 16 simultaneous commands per connection. Each command gets its own supervisor and working directory. Closing stdin cancels outstanding commands, joins the workers and exits. A connected client can keep a server alive between tasks.

- Use `--mcp` for `run_quiet`, `read_output` and `taxfree_status`. The client sends one JSON-RPC message per line, up to 1 MiB. The server handles per-request cancellation and supports parallel calls.
- Smart Output uses bounded stream previews. Log retention is opt-in. A session can retain up to four snapshots for ten minutes, at most 4 MiB per stream. Avoid retaining secrets. Reading a page needs the original server and the output ID.
- Use `--doctor` for passive checks and `--check-quiet` to test isolation without opening a window. On Windows, reserve `--check` for a deliberate foreground test outside fullscreen use.
- For direct CLI use, pass `--timeout 10m -- program arg1 arg2`. Arguments must be Unicode. Windows requires executable targets and an explicit `/d /s /c` plus one trusted script when using cmd.exe. The launcher owns a private desktop and a kill-on-close job. On Linux and macOS, use headless commands. Detached descendants can escape the original Unix process group. macOS still requires sandbox-exec.

## Build and verify

Use stable Rust and Node 24. From the repository root, run these through your trusted isolated launcher. Each line is a separate command.

```text
cargo test --locked --manifest-path rust/Cargo.toml
cargo build --locked --release --manifest-path rust/Cargo.toml
```

Windows x64

```text
rust/target/release/taxfree.exe --check-quiet
node rust/windows.mjs rust/target/release/taxfree.exe
node tests/mcp.mjs rust/target/release/taxfree.exe
node rust/lifecycle.mjs rust/target/release/taxfree.exe
```

Linux and macOS

```text
node tests/unix.mjs rust/target/release/taxfree
node tests/mcp.mjs rust/target/release/taxfree
node rust/lifecycle.mjs rust/target/release/taxfree
```

The [CI workflow](../.github/workflows/rust.yml) runs native Windows x64, Linux x64 and ARM64, and both Intel and Apple silicon macOS jobs. The shared [MCP tests](../tests/mcp.mjs) exercise the same protocol as the Go build. [Lifecycle tests](lifecycle.mjs) check that a second request can finish while another is busy and verify that the test child exits after cancellation and EOF.

## Windows memory test

Use Python with psutil and the optimized binaries you want to compare. For example, with the Go executable at `bin/taxfree.exe` and the Rust build above, run through your usual isolated launcher.

```text
python rust/idle.py bin/taxfree.exe rust/target/release/taxfree.exe
```

Each row reports the median of three new stdio servers. The client initializes MCP, lists tools and waits a second before sampling. The second row does ten isolated version calls before waiting. The client closes stdin and verifies each server exits. RSS includes shared resident pages. USS measures resident pages unique to that server. No log retention or working-set trimming is enabled.

Local Windows x64 comparison in MiB, from one run of [idle.py](idle.py) with three binaries

| Server | Idle USS | USS after 10 calls | Idle RSS | RSS after 10 calls |
| --- | ---: | ---: | ---: | ---: |
| Go 0.1.0 | 3.07 | 4.84 | 15.83 | 18.41 |
| Go 0.3.0 | 3.32 | 6.42 | 11.52 | 15.93 |
| Rust 0.3.0-rust.1 | 0.83 | 0.89 | 6.27 | 7.22 |

This samples the server alone after each workload, excluding the benchmark client and short-lived children. Long-lived sessions, large logs, concurrent jobs and different machines can change the results. Adding RSS across clients can count shared pages more than once.
