![Alt-Tab Tax. Productivity tax evasion.](docs/banner.svg)

**English** · [Deutsch](docs/de.md) · [简体中文](docs/zh-CN.md) · [日本語](docs/ja.md) · [한국어](docs/ko.md) · [Español](docs/es.md) · [Português (Brasil)](docs/pt-BR.md) · [Français](docs/fr.md)

https://github.com/user-attachments/assets/8c7885d0-917b-4625-93c8-3d875eb6f8c2

<sub>Made with <a href="https://github.com/theMikudev/NinoCut">NinoCut</a> &amp; <a href="https://github.com/anomalyco/baku">Baku</a>.</sub>

[**Install**](#install) · [Smart Output](#smart-output) · [Downloads](https://github.com/levox00/alt-tab-tax/releases/latest) · [Agent rules](AGENTS.md) · [Platform tests](https://github.com/levox00/alt-tab-tax/actions/workflows/ci.yml)

**Your agent can have the build. You're using the screen.**

It's a 1v1. Your coding agent has decided that now would be a great time to show you PowerShell.

`taxfree` is a native Rust launcher for unattended commands on Windows, macOS and Linux. It sends output and exit codes back to the caller. One executable, with a CLI and a local MCP server. No tray app, injected DLL or keyboard hook.

[**Rust 0.4.1**](https://github.com/levox00/alt-tab-tax/releases/tag/v0.4.1) · [Build and test](#build-and-test) · [Memory measurements](docs/development.md#windows-memory-test)

## Install

**Upgrading?** Download and verify the new archive below. Extract it to a new stable folder, then update the executable path in your existing MCP entry or rerun the bundled setup for the same scope. Keep your existing approval settings. Restart the client and confirm `taxfree_status` reports `0.4.1` and the new path. Prebuilt packages need no Rust toolchain.

**Install with your agent** · Pick a scope and a mode in one reply.

| Mode | When the MCP tool is missing before the first attempt |
| --- | --- |
| **Auto** (recommended) | Use the trusted Taxfree launcher directly only when your existing rules permit it. |
| **Strict** | Stop and report the missing MCP tool. No fallback or request to bypass Taxfree. |

Both modes let agents and subagents correct an ordinary failed test and rerun it through the same working Taxfree route within the original task. A launcher failure or uncertain isolation stops that launch. Existing approvals, explicit pauses and one-shot limits still apply. The mode changes agent instructions. Your client can still require approval.

```text
Set up Alt-Tab Tax by levox00. Ask both questions in one message and wait for both answers.
Where should it apply?
1. Global — all my projects in this client
2. This project only — use the current project root
3. A specific directory — ask for its path and whether to include nested repos

Which mode should I use?
- Auto (recommended) uses Taxfree MCP directly. A trusted Taxfree fallback is only
  allowed if MCP is missing before the first attempt and policy permits it.
- Strict requires Taxfree MCP. If it is unavailable, stop and report. No fallback.
In either mode, fix and retest ordinary failures within existing permissions without
asking again. Stop on launch or isolation failure. Pass the same rules to subagents.
Use setup.mjs with --mode auto or --mode strict as chosen, or merge the matching
rules manually. Preserve any stricter rules.

Before my answer, don't run tools, download anything or edit files.
Then follow the manual setup in https://github.com/levox00/alt-tab-tax#install
Download the build for my OS and CPU. Verify its checksum before extracting.
Preview the bundled setup.mjs plan or follow the manual merge instructions.
Configure taxfree MCP, the portable skill and focus rules only in the chosen scope.
Keep existing settings and approvals. Avoid duplicate entries.
If the client can't honor that scope, ask me before changing anything.
Report changed paths. Test run_quiet with focus-ok in the chosen scope.
If a restart is needed first, tell me how to finish the test.
```

<details>
<summary><strong>Optional Codex setup helper</strong> · Preview, apply, update or remove</summary>

After checking the archive, keep it unpacked at a stable path. Use Node 24.2+ with the included [setup.mjs](setup.mjs). An agent should use its existing trusted file API to import the module and call `setup({scope, root, mode})`. Follow existing launch rules when invoking the CLI. This example uses a project root.

```sh
node setup.mjs project /absolute/project --mode auto
node setup.mjs project /absolute/project --mode auto --apply
node setup.mjs project /absolute/project --remove --apply
```

To select Strict, replace `--mode auto` with `--mode strict` for both preview and apply. Use the removal command only when uninstalling. Omitting `--mode` keeps a previously selected mode and defaults to Auto on a fresh install. A preview reports the effective mode and changed paths. The helper never starts a prompt. Restart the client or start a fresh session to load changed instructions.

Choose `global` with your existing absolute Codex home, `project` with a project root, or `directory` with the selected directory. Subrepositories need their own setup when they ignore parent rules. No files change without `--apply` (or `apply: true`). Preview removal with `--remove`. Apply again from a newer release to update managed files.

The helper registers the executable next to it, merges a marked block in the selected instructions and config, and installs the [portable skill](skills/alt-tab-tax/SKILL.md) under `skills` in Codex home or `.agents/skills` in the selected folder. It backs up changed files in `.taxfree-backups` beside the config. Keep these private. Review the manual instructions below for custom skills, edited blocks or existing unmanaged MCP entries. Removal keeps the backups and the downloaded package. Restart the client to load changes.

</details>

<details>
<summary><strong>🛠️ Manual install</strong> · Downloads, scope, MCP config and a quick test</summary>

### 1. Pick your build

| Platform | Download | What keeps it quiet |
| --- | --- | --- |
| Windows 10/11 | [x64 ZIP](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-windows-x64.zip) | A new, invisible Win32 desktop and a kill-on-close job |
| macOS | [Apple silicon](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-macos-arm64.tar.gz) · [Intel](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-macos-x64.tar.gz) | A separate process session and a profile restricting WindowServer, Launch Services, `open` and `osascript` |
| Linux | [x64](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-linux-x64.tar.gz) · [ARM64](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-linux-arm64.tar.gz) | A separate process session, private runtime directory and no inherited X11, Wayland or desktop bus address |

On Linux and macOS, use CLI and headless tools. These platforms do **not** create a second graphical desktop. A GUI-dependent task may fail. macOS requires the [deprecated sandbox-exec utility](https://man.freebsd.org/cgi/man.cgi?query=sandbox-exec&sektion=1&manpath=macOS+26.7). If the system refuses the profile, taxfree never retries without it. The release binaries are unsigned by a publisher and the macOS downloads are not notarized. Build from source if your system requires it.

Download [SHA256SUMS.txt](https://github.com/levox00/alt-tab-tax/releases/latest/download/SHA256SUMS.txt) from the same release. Compare the hash of the **archive** with the entry for its exact filename before extracting. Stop on a mismatch.

- **Windows** — Run `Get-FileHash .\alt-tab-tax-windows-x64.zip -Algorithm SHA256` in PowerShell. Extract the ZIP to a stable location such as `C:\Tools\AltTabTax`.
- **macOS** — Run `shasum -a 256 alt-tab-tax-macos-arm64.tar.gz` (use `x64` on Intel).
- **Linux** — Run `sha256sum alt-tab-tax-linux-x64.tar.gz` (use `arm64` on ARM).

On macOS or Linux, extract the archive and run these commands from its directory.

```sh
mkdir -p "$HOME/.local/bin"
install -m 755 taxfree "$HOME/.local/bin/taxfree"
```

### 2. Choose where the agent uses it

One executable can serve multiple projects. In [Codex](https://developers.openai.com/codex/mcp/), choose **one row** for the [instructions](https://developers.openai.com/codex/guides/agents-md/) and MCP config.

| Scope | Agent instructions | MCP config |
| --- | --- | --- |
| All projects for this user | `~/.codex/AGENTS.md` | `~/.codex/config.toml` |
| Current project only | `<project>/AGENTS.md` | `<project>/.codex/config.toml` |
| Specific directory | `<folder>/AGENTS.md` | `<folder>/.codex/config.toml` |

If you set `CODEX_HOME`, use it in place of `~/.codex`. Codex loads project config only in trusted projects. Start the session in the chosen directory. A nested Git repo can have its own root and skip parent files. Repeat the project setup for each nested repo you want to include. Check for existing global rules before relying on a narrower scope.

### 3. Connect your agent

For a manual install, use the same mode in both `AGENTS.md` and `skills/alt-tab-tax/SKILL.md`. The shipped files use Auto. For Strict, change **Taxfree mode · auto** to **Taxfree mode · strict**, remove the bullets marked **Auto only.** and place this line below the heading in both files.

> Use only Taxfree MCP run_quiet for unattended launches. If unavailable, stop and report it. No fallback or bypass requests.

Keep any stricter rules already in force. If upgrading by hand, update the instructions as well as the executable.

For Codex, copy the packaged `skills/alt-tab-tax` directory into your selected `skills` directory under Codex home or `.agents/skills` in the chosen project or folder. Preserve custom skills.

Merge the [focus rules](AGENTS.md) into the selected instructions. If an active `AGENTS.override.md` takes precedence there, merge into that file instead. Preserve existing instructions and approval settings.

Add or update this table once in the selected config. Set `command` to the **absolute path** of your executable. On macOS or Linux that might be `/Users/alex/.local/bin/taxfree` or `/home/alex/.local/bin/taxfree`. For other MCP clients, use the same executable and argument as a local stdio server with the client's equivalent scope.

```toml
[mcp_servers.taxfree]
command = 'C:\Tools\AltTabTax\taxfree.exe'
args = ["--mcp"]
tool_timeout_sec = 620
```

### 4. Check the connection

Start a fresh agent session in the chosen location. Ask it to call **taxfree → run_quiet** with the arguments for your platform. Expect `exit_code: 0` and `focus-ok` on stdout. Check the tool log for a direct call. A shell that opens PowerShell first can still interrupt you.

**macOS and Linux**

```json
{"program":"/bin/echo","args":["focus-ok"],"timeout_ms":5000}
```

**Windows**

```json
{"program":"cmd.exe","args":["/d","/s","/c","echo focus-ok"],"timeout_ms":5000}
```

The optional `cwd` is an absolute path on the host. Output is UTF-8 text capped at 64 KiB per stream. Check `truncated` and `exit_code`. For binary data or larger logs, use the direct runner with pipes or write files.

</details>

**Trust boundary.** Only connect clients you trust to run programs with your account. The tool can access files and the network. Keep existing approval controls. There is no network listener. The focus protections are not a security boundary.

## Smart Output

Ten thousand test lines. One failure. Your agent needs the assertion.

In MCP, `run_quiet` recognizes common Go, Cargo, npm, pytest and Git transfer commands. It groups routine output, counts consecutive repeats and keeps diagnostic context when a long log overflows. Plain CLI pipes are unchanged. The filters run locally with no model or external service.

```text
[5000 routine lines]
cart.ts:82 expected 19.99, received 24.99
[4999 routine lines]
Tests: 1 failed, 9999 passed
```

The [Rust regression test](https://github.com/levox00/alt-tab-tax/blob/main/src/output.rs) checks that the assertion survives among 9,999 passing cases in a preview under 150 bytes. Results depend on the command and its output.

<details>
<summary><strong>Choose a preview, read a saved log or compare two runs</strong></summary>

| `run_quiet` option | Effect |
| --- | --- |
| `output_mode: "auto"` | Default. Short logs through 1 KiB stay intact within budget. Known builds and tests get up to 8 KiB per stream. Unknown commands and common data flags get up to 64 KiB with a head and tail on overflow. |
| `output_mode: "smart"` | Also compact short or custom human logs. Preserve diagnostic lines with nearby context when possible. |
| `output_mode: "raw"` | Skip filtering and return the original UTF-8 prefix up to the limit. Use for code, paths, JSON and diffs. The CLI remains the choice for binary pipes. |
| `token_budget` | Optional 128–131072. Conservatively allow one UTF-8 byte per requested token across both streams before JSON encoding. Overrides the default preview size, still capped at 64 KiB per stream. The allowance is independent of model-specific tokenization. |
| `retain_output: true` | Keep the full UTF-8 streams in this server's RAM for later reading. Off by default. |
| `delta_from` | Use a previous `output_id` with the same executable, args and cwd. Runs the command again, removes matching first and last lines, reports the changed span and saves a fresh snapshot. Cannot be combined with `raw`. |

For a repeatable, non-sensitive build, pass real absolute paths to `run_quiet`.

```json
{"program":"/home/alex/.cargo/bin/cargo","args":["test","--locked"],"cwd":"/work/app","token_budget":2048,"retain_output":true}
```

Check `exit_code` and `truncated`. A true flag means a partial, condensed or delta response. `stdout_reduced` and `stderr_reduced` identify shortened previews. A heuristic can miss important text. For a saved log, pass the returned ID to `read_output` to inspect it without running the build again.

```json
{"output_id":"ID_FROM_RUN","stream":"stdout","offset":0,"limit":4096}
```

Follow `next_offset` until `eof`. Byte offsets must fall on a UTF-8 boundary. Pages allow 4 to 65,536 bytes. Read `stderr` separately. The last four retained runs expire after ten minutes or when the server exits. If either stream exceeds 4 MiB or contains invalid UTF-8, `retention_error` explains why there is no snapshot or delta. Avoid storing secrets. A client with the ID on this server can read the original text.

</details>

## Diagnostics

Call `taxfree_status` with an optional absolute `cwd` to see the running MCP version, server paths and directory availability without starting anything. It checks executable identity, size and modification time against startup. If the file changed or moved, verify the client configuration and restart the server. `taxfree --doctor` reports the CLI process's view. Neither inspects the client's configuration or measures focus.

`taxfree --check-quiet` runs a separate, windowless isolation test. Windows checks that the child uses a private desktop separate from its parent and the input desktop, with no console window. Unix uses the headless check below.

## What does --check test?

**Linux and macOS** run a child through the real launcher, verify the new session, private runtime directory and display settings, and exit without opening a window. On macOS the child also verifies that the profile prevents it from executing `/usr/bin/open`. These checks do not measure changes to the foreground app.

**Windows** measures actual foreground changes. From an already open PowerShell prompt, outside a match, run this once and keep the same window active.

```powershell
.\taxfree.exe --check 2>&1 | Out-String
```

The probe checks that its desktop differs from the input desktop before creating a real window. That window tries to take focus 12 times. The observer samples the foreground window and exits with an error if it sees a change. Look for `attempts=12` and `foreground_changes=0`. Switching apps during the test also counts. This is a sample of one run, not proof about every app.

## No MCP client?

Use an existing Node process. **Launch taxfree first.** Pass arguments separately and keep the outer shell disabled.

```js
import { execFile } from 'node:child_process'
import { promisify } from 'node:util'

const run = promisify(execFile)
const win = process.platform === 'win32'
const launcher = win ? String.raw`C:\Tools\AltTabTax\taxfree.exe` : process.env.HOME + '/.local/bin/taxfree'
const result = run(launcher,
  ['--timeout', '30s', '--', win ? 'git.exe' : 'git', 'status', '--short'],
  { shell: false, windowsHide: true })
result.child.stdin.end()
console.log((await result).stdout)
```

For manual use from an existing PowerShell, pipe the output so the shell waits for the GUI-subsystem executable. It never allocates a console. Unredirected console streams go to NUL.

```powershell
.\taxfree.exe --timeout 30s -- git.exe status --short 2>&1 | Out-String
.\taxfree.exe -- powershell.exe -NoProfile -NonInteractive -Command 'Write-Output 42' 2>&1 | Out-String
$LASTEXITCODE
```

On Windows use a native `.exe` or specify the interpreter yourself. For CMD scripts use `cmd.exe /d /s /c` followed by **one trusted script string**. Never interpolate untrusted text into a shell script. If Windows PowerShell prints question marks, set `[Console]::OutputEncoding = [Text.UTF8Encoding]::new($false)` inside the script.

| Outcome | Exit code |
| --- | --- |
| Program finished | Its own exit code |
| Invalid options | 2 |
| Time limit reached | 124 |
| Isolation or process launch failed | 125 |

A child can also return those numbers. Check stderr for the `taxfree:` prefix. The default limit is 10 minutes, the maximum 24 hours.

## What stays on your screen?

| Workload | What to expect |
| --- | --- |
| Local build, tests, headless renderer | Working directory, arguments and pipes pass through. Unix desktop-related environment variables are filtered |
| Windows descendants | The Windows job ends remaining processes when the root exits or times out |
| Unix descendants | Cleanup targets the original process group on root exit, timeout, SIGINT, SIGTERM or SIGHUP. Detached groups or a forcibly killed launcher can leave processes running |
| Explicit connections to a display or an existing service | Can bypass environment-based suppression. Use background flags and separate profiles |
| Interactive prompts, installers, persistent servers | Poor fit. A hidden prompt can hang until timeout |
| Already running browser, IDE, system service, UAC, driver overlay | Outside the launcher's control. Avoid app handoffs and use a separate headless profile |
| Another tool starts an outer terminal or bypasses the launcher | Unprotected. Check your agent's actual tool calls |

The launcher never changes focus back or switches the input desktop. Windows receives a fresh [desktop name](https://learn.microsoft.com/en-us/windows/win32/winstation/thread-connection-to-a-desktop), hidden startup flags and an [explicit job and handle list](https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-updateprocthreadattribute) at process creation. If setup fails, the command fails. There is no retry on the user's desktop.

## Build and test

Use the current stable Rust toolchain and Node.js 24.2+ for integration tests. Run these commands from the repository root through your trusted isolated launcher.

```text
cargo fmt --all -- --check
cargo clippy --locked --all-targets -- -D warnings
cargo test --locked
cargo build --release --locked
node tests/setup.mjs
```

The executable is `target/release/taxfree.exe` on Windows and `target/release/taxfree` on macOS and Linux. The Windows build uses the GUI subsystem to avoid creating a console at startup. The CLI and MCP server share one binary.

See the [platform tests, packaging and memory measurements](docs/development.md), [third-party notices](THIRD_PARTY_NOTICES.txt) and [native CI runs](https://github.com/levox00/alt-tab-tax/actions/workflows/ci.yml). The previous Go implementation is preserved in [v0.3.0](https://github.com/levox00/alt-tab-tax/tree/v0.3.0).
