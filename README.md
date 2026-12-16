![Alt-Tab Tax. Productivity tax evasion.](docs/banner.svg)

[**Downloads**](https://github.com/levox00/alt-tab-tax/releases/latest) · [Agent rules](AGENTS.md) · [Platform tests](https://github.com/levox00/alt-tab-tax/actions/workflows/ci.yml) · [Deutsch](docs/de.md)

**Your agent can have the build. You're using the screen.**

It's a 1v1. Your coding agent has decided that now would be a great time to show you PowerShell.

`taxfree` runs unattended commands on Windows, macOS and Linux. It sends output and exit codes back to the caller. One executable, with a CLI and a local MCP server. No tray app, injected DLL or keyboard hook.

## Pick your build

| Platform | Download | What keeps it quiet |
| --- | --- | --- |
| Windows 10/11 | [x64 ZIP](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-windows-x64.zip) | A new, invisible Win32 desktop and a kill-on-close job |
| macOS | [Apple silicon](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-macos-arm64.tar.gz) · [Intel](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-macos-x64.tar.gz) | A separate process session and a profile restricting WindowServer, Launch Services, `open` and `osascript` |
| Linux | [x64](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-linux-x64.tar.gz) · [ARM64](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-linux-arm64.tar.gz) | A separate process session, private runtime directory and no inherited X11, Wayland or desktop bus address |

On Linux and macOS, use CLI and headless tools. These platforms do **not** create a second graphical desktop. A GUI-dependent task may fail. macOS requires the [deprecated sandbox-exec utility](https://man.freebsd.org/cgi/man.cgi?query=sandbox-exec&sektion=1&manpath=macOS+26.7). If the system refuses the profile, taxfree never retries without it. The release binaries are unsigned by a publisher and the macOS downloads are not notarized. Build from source if your system requires it.

On macOS or Linux, extract your archive and run from its directory.

```sh
./taxfree --check
./taxfree --timeout 30s -- /bin/echo focus-ok
mkdir -p "$HOME/.local/bin"
install -m 755 taxfree "$HOME/.local/bin/taxfree"
```

## Connect your agent

1. Use a stable path to the executable. Extract the ZIP on Windows. On macOS or Linux, use the absolute path from the previous step, for example `/Users/alex/.local/bin/taxfree` or `/home/alex/.local/bin/taxfree`.
2. Connect the executable directly as a local stdio MCP server. For [Codex](https://developers.openai.com/codex/mcp/), merge this block into the trusted project's `.codex/config.toml` or your user config.

```toml
[mcp_servers.taxfree]
command = 'C:\Tools\AltTabTax\taxfree.exe'
args = ["--mcp"]
tool_timeout_sec = 620
```

3. Merge [AGENTS.md](AGENTS.md) into the project's agent instructions. Restart the client or open a fresh session. Verify that **every** command in the tool log uses `run_quiet`. An existing shell tool that launches PowerShell first can still interrupt you.

Try this tool call in the MCP client on macOS or Linux. Expect `exit_code: 0` and `focus-ok` on stdout.

```json
{"program":"/bin/echo","args":["focus-ok"],"timeout_ms":5000}
```

On Windows use the following arguments.

```json
{
  "program": "cmd.exe",
  "args": ["/d", "/s", "/c", "echo focus-ok"],
  "timeout_ms": 5000
}
```

The optional `cwd` is an absolute path on the host. Output is UTF-8 text capped at 64 KiB per stream. Check `truncated` and `exit_code`. For binary data or larger logs, use the direct runner with pipes or write files.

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
