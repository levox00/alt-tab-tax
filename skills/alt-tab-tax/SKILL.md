---
name: alt-tab-tax
description: Route unattended local program starts through Taxfree and choose safe output settings for builds, tests, diagnostics and data commands. Use in projects configured for Alt-Tab Tax.
---

# Alt-Tab Tax

Keep the user's current app focused. Check process pauses and existing approvals before every launch, including diagnostic commands. Pass the same restrictions to delegated work.

1. For pure reads and edits, use an existing file API. Consider whether a tool could indirectly start a terminal, open an editor or hand a URL to a running browser.
2. Use **taxfree / run_quiet** directly for each trusted non-interactive command. Supply the executable and working directory as absolute paths, arguments individually and a suitable `timeout_ms`. Never put a shell in front of Taxfree.
3. On Windows choose an EXE. For npm use Node with the installed `npm-cli.js`. On Linux and macOS use CLI or headless tools and leave display and session settings alone. Avoid helpers that request focus from existing apps. Use a fresh browser profile, a background renderer and file previews. Keep a test server and its client in the same supervised command.
4. Check the exit code, both streams and `truncated`. A partial result cannot establish that a search found nothing. Use the [output guide](references/output.md) for logs, data or repeated builds.
5. On launcher or isolation failure stop that command. Never retry through a shell, another launcher or a personal application. Continue independent file work. If allowed, use `taxfree_status` with the requested `cwd` for passive diagnostics. Compare the returned version, executable and directory with the selected configuration. Report any mismatch before further starts.

If MCP is absent before the first attempt, follow the project's trusted direct-launch policy only if it allows one. If isolation is uncertain, stop. A visible UI requires an explicit request for that step. Keep `--check` on Windows separate from unattended work and never run it during a fullscreen session.
