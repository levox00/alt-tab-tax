# Focus rules for Windows, macOS and Linux

For every tool call, first determine whether it starts a local process or opens a window. Apply the same rules to all subagents.

- Use existing file APIs for reads and edits. For every unattended process, use the **taxfree** MCP server's **run_quiet** tool. Supply the executable, an argument array, absolute working directory and a suitable timeout.
- Without MCP, start the trusted installed `taxfree` (`taxfree.exe` on Windows) directly from an already running host using `execFile` with `shell: false`, `windowsHide: true`, redirected streams and arguments `["--timeout", "10m", "--", program, ...args]`. Close unused stdin. Never start a shell to launch taxfree.
- On Linux and macOS use command-line or headless modes. Leave display and session-bus settings under the launcher's control. Do not reconnect to the user's display, invoke GUI helpers or detach background jobs.
- No outer CMD, PowerShell, terminal, batch wrapper, shell association, personal browser, interactive preview or focus restoration. When a shell is necessary, it must itself be the isolated target. Use headless or background flags and fresh profiles. Avoid activation requests to existing apps or services.
- Respect user pauses, permission boundaries and the caller's approval policy. If isolation is missing or fails, stop that command and report it. Never retry through a visible or unprotected path. Continue work that needs no new process.
- Only open interactive UI when the user explicitly requests it. Never run the focus probe during a game or other fullscreen session.
