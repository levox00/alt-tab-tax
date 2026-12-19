![Alt-Tab Tax. Productivity tax evasion.](docs/banner.svg)

**English** · [Deutsch](docs/de.md) · [简体中文](docs/zh-CN.md) · [日本語](docs/ja.md) · [한국어](docs/ko.md) · [Español](docs/es.md) · [Português (Brasil)](docs/pt-BR.md) · [Français](docs/fr.md)

https://github.com/user-attachments/assets/8c7885d0-917b-4625-93c8-3d875eb6f8c2

<sub>Made with <a href="https://github.com/theMikudev/NinoCut">NinoCut</a> &amp; <a href="https://github.com/anomalyco/baku">Baku</a>.</sub>

[**Install**](#install) · [Downloads](https://github.com/levox00/alt-tab-tax/releases/latest) · [Agent rules](AGENTS.md) · [Platform tests](https://github.com/levox00/alt-tab-tax/actions/workflows/ci.yml)

**Your agent can have the build. You're using the screen.**

It's a 1v1. Your coding agent has decided that now would be a great time to show you PowerShell.

`taxfree` runs unattended commands on Windows, macOS and Linux. It sends output and exit codes back to the caller. One executable, with a CLI and a local MCP server. No tray app, injected DLL or keyboard hook.

## Install

**Install with your agent** · Copy the prompt, pick a scope, get back to the match.

```text
Set up Alt-Tab Tax by levox00. First ask me where to enable it and wait for my answer.
1. Global — all my projects in this client
2. This project only — use the current project root
3. A specific directory — ask for its path and whether to include nested repos

Before my answer, don't run tools, download anything or edit files.
Then follow the manual setup in https://github.com/levox00/alt-tab-tax#install
Download the build for my OS and CPU. Verify its checksum before extracting.
Configure taxfree MCP and merge the focus rules only in the chosen scope.
Keep existing settings and approvals. Avoid duplicate entries.
If the client can't honor that scope, ask me before changing anything.
Report changed paths. Test run_quiet with focus-ok in the chosen scope.
If a restart is needed first, tell me how to finish the test.
```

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

Go 1.26+ and Node 24 for integration tests. On Linux and macOS run the following from the repository root.

```sh
go mod verify
go vet ./...
go test ./...
CGO_ENABLED=0 go build -trimpath -ldflags '-s -w' -o taxfree ./cmd/taxfree
node tests/unix.mjs ./taxfree
node tests/mcp.mjs ./taxfree
```

On Windows keep `-H=windowsgui` in release builds. A default console build could open a window before the first line of Go runs.

```powershell
go mod verify
go vet ./...
go test ./...
go build -trimpath -ldflags '-H=windowsgui -s -w' -o bin/taxfree.exe ./cmd/taxfree
node tests/mcp.mjs ./bin/taxfree.exe
```

The Windows suite exercises Unicode argv, binary pipes, both Windows shells, timeouts and three generations of real processes. Run `--check` separately on an unlocked desktop. [Third-party notices](THIRD_PARTY_NOTICES.txt).
