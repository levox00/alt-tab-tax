# Taxfree in Rust

The CLI and MCP server share one native executable. Building from source leaves your installed server and configuration alone. See the [installation guide](../README.md#install) to switch a client to a new build.

## What stays resident

Each connected client owns its own process and log history. The idle server waits for input on stdin. It starts workers on demand, with up to 16 simultaneous commands per connection. Each command gets its own supervisor and working directory. Closing stdin cancels outstanding commands, joins the workers and exits. A connected client can keep a server alive between tasks.

- Use `--mcp` for `run_quiet`, `read_output` and `taxfree_status`. The client sends one JSON-RPC message per line, up to 1 MiB. The server handles per-request cancellation and supports parallel calls.
- Smart Output uses bounded stream previews. Log retention is opt-in. A session can retain up to four snapshots for ten minutes, at most 4 MiB per stream. Avoid retaining secrets. Reading a page needs the original server and the output ID.
- Use `--doctor` for passive checks and `--check-quiet` to test isolation without opening a window. On Windows, reserve `--check` for a deliberate foreground test outside fullscreen use.
- For direct CLI use, pass `--timeout 10m -- program arg1 arg2`. Arguments must be Unicode. Windows requires executable targets and an explicit `/d /s /c` plus one trusted script when using cmd.exe. The launcher owns a private desktop and a kill-on-close job. On Linux and macOS, use headless commands. Detached descendants can escape the original Unix process group. macOS still requires sandbox-exec.

## Build and verify

Use stable Rust and Node 24.2+. From the repository root, run these through your trusted isolated launcher. Each line is a separate command.

```text
cargo test --locked
cargo build --locked --release
node tests/setup.mjs
```

Windows x64

```text
target/release/taxfree.exe --check-quiet
node tests/windows.mjs target/release/taxfree.exe
node tests/mcp.mjs target/release/taxfree.exe
node tests/lifecycle.mjs target/release/taxfree.exe
```

Linux and macOS

```text
node tests/unix.mjs target/release/taxfree
node tests/mcp.mjs target/release/taxfree
node tests/lifecycle.mjs target/release/taxfree
```

The [CI workflow](https://github.com/levox00/alt-tab-tax/actions/workflows/ci.yml) tests Windows x64, Linux x64 and ARM64, and both Intel and Apple silicon macOS. Lifecycle tests check parallel commands, explicit cancellation and cleanup when the client closes stdin. The Windows suite also checks CMD, PowerShell and three generations of processes on a private desktop.

## Release archives

After a locked release build in a clean checkout, run `rustc --print sysroot` using the same toolchain. Pass the resulting directory as one argument to `node scripts/package.mjs`. The script stages an explicit list of files including the toolchain’s standard library notices, creates a ZIP or tarball in `target/`, then extracts it in a temporary directory. It compares all files, checks the version, architecture and isolation, installs the package in a disposable project and runs the MCP tests with the unpacked executable. Only publish archives that passed these checks for the same commit, along with `SHA256SUMS.txt`.

## Windows memory test

Use Python with psutil and the optimized binaries you want to compare. For example, with an earlier executable at `bin/taxfree.exe` and the Rust build above, run through your usual isolated launcher.

```text
python tests/idle.py bin/taxfree.exe target/release/taxfree.exe
```

Each row reports the median of three new stdio servers. The client initializes MCP, lists tools and waits a second before sampling. The second row does ten isolated version calls before waiting. The client closes stdin and verifies each server exits. RSS includes shared resident pages. USS measures resident pages unique to that server. No log retention or working-set trimming is enabled.

Historical Windows x64 measurements in MiB from [idle.py](https://github.com/levox00/alt-tab-tax/blob/main/tests/idle.py). The Rust row measures the preview build. Rerun the benchmark to measure 0.4.0 on your machine.

| Server | Idle USS | USS after 10 calls | Idle RSS | RSS after 10 calls |
| --- | ---: | ---: | ---: | ---: |
| Go 0.1.0 | 3.07 | 4.84 | 15.83 | 18.41 |
| Go 0.3.0 | 3.32 | 6.42 | 11.52 | 15.93 |
| Rust 0.3.0-rust.1 | 0.83 | 0.89 | 6.27 | 7.22 |

This samples the server alone after each workload, excluding the benchmark client and short-lived children. Long-lived sessions, large logs, concurrent jobs and different machines can change the results. Adding RSS across clients can count shared pages more than once.
