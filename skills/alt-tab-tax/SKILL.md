---
name: alt-tab-tax
description: Use Taxfree by default for authorized unattended launches in configured projects, including Windows builds, tests and diagnostics. Choose safe output settings for logs and data.
---

# Alt-Tab Tax

**Taxfree mode · auto**

**Use Taxfree directly for already authorized unattended work, including Windows tests and builds.** Do not ask whether to use Taxfree. Apply the strictest applicable mode. Route any necessary question through the lead agent once. Check the underlying action's permissions, sandbox and safety requirements before every launch. Honor process pauses even for diagnostics. Pass the selected mode, permissions, pauses and error handling to subagents.

1. Use an existing file API for pure reads and edits. These need no process launch. Consider whether a tool could indirectly start a terminal, open an editor or hand a URL to a running browser.
2. Use **taxfree / run_quiet** directly for each trusted non-interactive command. Supply the executable and working directory as absolute paths, arguments individually and a suitable `timeout_ms`. Never put a shell in front of Taxfree.
3. On Windows choose an EXE. For npm use Node with the installed `npm-cli.js`. On Linux and macOS use CLI or headless tools and leave display and session settings alone. Avoid helpers that request focus from existing apps. Use a fresh browser profile, a background renderer and file previews. Keep a test server and its client in the same supervised command.
4. Check the exit code, both streams and `truncated`. A partial result cannot establish that a search found nothing. Use the [output guide](references/output.md) for logs, data or repeated builds.
5. Visible or interactive UI always requires explicit consent for that step. Never run the Windows `--check` focus probe during a fullscreen session.

## After a failure

- **A failed test is a result.** A nonzero `exit_code` or MCP `isError` alone does not establish a launcher failure or impose a process pause. If the output shows the program ran and failed (for example a bad key, assertion or compile error), check for partial effects, fix it within scope and rerun the corrected test through the same working Taxfree route without asking again. Avoid blind retries, duplicate writes and attempts beyond a one-run approval.
- **Uncertain launch or isolation.** Stop the affected launch and report the blocker. Never switch launch routes after a failure. Check both streams and available evidence first, including after a timeout. No result or an unclear launch requires investigation before another start. If allowed, use `taxfree_status` for passive diagnostics and continue independent file work.

- **Auto only.** Only if MCP is absent before the first attempt and policy permits it, invoke the trusted installed Taxfree executable first from an already running host with no outer shell, hidden windows and redirected streams. Stop if isolation is uncertain.

- **Auto only.** On Windows, only if policy allows a one-step exception and both `run_quiet` and the permitted Taxfree fallback are unavailable and an essential step genuinely requires a launch without Taxfree, pause that step. Name the program, explain the specific blocker and the likely effects, including any risk to focus. Ask “May I run this specific step once without Taxfree?” and wait.

Never launch outside Taxfree without explicit consent. Consent applies only to that step. It cannot override the selected mode, stricter rules or pauses, authorize an automatic retry after a launch failure or grant permission for visible or interactive UI.
