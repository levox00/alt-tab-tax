![Alt-Tab Tax. Productivity tax evasion.](docs/banner.svg)

[**Download for Windows x64**](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-windows-x64.zip) · [Agent rules](AGENTS.md) · [Windows tests](https://github.com/levox00/alt-tab-tax/actions/workflows/windows.yml) · [Deutsch](docs/de.md)

**Your agent can have its own desktop. You're using this one.**

It's a 1v1. Your coding agent has decided that now would be a great time to show you PowerShell.

`taxfree.exe` runs unattended Windows commands on a separate, invisible Win32 desktop. It sends output and exit codes back to the caller. One portable executable. No tray app, injected DLL, keyboard hook or admin install.

## Give your agent the other desktop

1. Extract the [release ZIP](https://github.com/levox00/alt-tab-tax/releases/latest) to a stable location. Adjust the example path below.
2. Connect the executable directly as a local stdio MCP server. For [Codex](https://developers.openai.com/codex/mcp/), merge this block into the trusted project's `.codex/config.toml` or your user config.

```toml
[mcp_servers.taxfree]
command = 'C:\Tools\AltTabTax\taxfree.exe'
args = ["--mcp"]
tool_timeout_sec = 620
```

3. Merge [AGENTS.md](AGENTS.md) into the project's agent instructions. Restart the client or open a fresh session. Verify that **every** command in the tool log uses `run_quiet`. An existing shell tool that launches PowerShell first can still interrupt you.

Try this tool call in the MCP client. Expect `exit_code: 0` and `focus-ok` on stdout.

```json
{
  "program": "cmd.exe",
  "args": ["/d", "/s", "/c", "echo focus-ok"],
  "timeout_ms": 5000
}
```

The optional `cwd` is an absolute Windows path. Output is UTF-8 text capped at 64 KiB per stream. Check `truncated` and `exit_code`. For binary data or larger logs, use the direct runner with pipes or write files.

**Trust boundary.** Only connect clients you trust to run programs with your Windows account. The tool can access files and the network. Keep existing approval controls. There is no network listener, and desktop isolation does not sandbox commands.

## Check the actual focus behavior

From an **already open** PowerShell prompt, outside a match, run this once and keep the same window active.

```powershell
.\taxfree.exe --check 2>&1 | Out-String
```

The probe checks that its desktop differs from the input desktop before creating a real window. That window tries to take focus 12 times. The observer samples the foreground window and exits with an error if it sees a change. Look for `attempts=12` and `foreground_changes=0`. Switching apps during the test also counts. This is a sample of one run, not proof about every app.

## No MCP client?

Use an existing Node process. **Launch the EXE first.** Pass arguments separately and keep the outer shell disabled.

```js
import { execFile } from 'node:child_process'
import { promisify } from 'node:util'

const run = promisify(execFile)
const result = run(String.raw`C:\Tools\AltTabTax\taxfree.exe`,
  ['--timeout', '30s', '--', 'git.exe', 'status', '--short'],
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

Use a native `.exe` or specify the interpreter yourself. For CMD scripts use `cmd.exe /d /s /c` followed by **one trusted script string**. Never interpolate untrusted text into a shell script. If Windows PowerShell prints question marks, set `[Console]::OutputEncoding = [Text.UTF8Encoding]::new($false)` inside the script.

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
| Local build, tests, PowerShell, CMD, headless renderer | A fresh desktop per call, with inherited working directory and environment |
| Normal child processes | Same desktop. The Windows job ends remaining processes when the root exits or times out |
| Interactive prompts, installers, persistent servers | Poor fit. A hidden prompt can hang until timeout |
| Already running browser, IDE, system service, UAC, driver overlay | Outside the launcher's control. Avoid app handoffs and use a separate headless profile |
| Another tool starts an outer terminal or bypasses the launcher | Unprotected. Check your agent's actual tool calls |

The launcher never changes focus back or switches the input desktop. Windows receives a fresh [desktop name](https://learn.microsoft.com/en-us/windows/win32/winstation/thread-connection-to-a-desktop), hidden startup flags and an [explicit job and handle list](https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-updateprocthreadattribute) at process creation. If setup fails, the command fails. There is no retry on the user's desktop.

## Build and test

Windows 10/11 x64, Go 1.26+ and Node 24 for the MCP smoke test. Keep `-H=windowsgui` in release builds. A default console build could open a window before the first line of Go runs.

```powershell
go mod verify
go vet ./...
go test ./...
go build -trimpath -ldflags '-H=windowsgui -s -w' -o bin/taxfree.exe ./cmd/taxfree
node tests/mcp.mjs ./bin/taxfree.exe
```

The Windows suite exercises Unicode argv, binary pipes, both Windows shells, timeouts and three generations of real processes. Run `--check` separately on an unlocked desktop. [Third-party notices](THIRD_PARTY_NOTICES.txt).
