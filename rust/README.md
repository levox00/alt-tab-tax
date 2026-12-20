# Taxfree in Rust

Development branch for a native replacement. The Go implementation stays in place as a reference. This branch does not switch your installed MCP server.

## Windows memory test

From the repository root, use a Python environment with psutil. Run through your usual isolated launcher.

```text
python rust/idle.py bin/smart-030.exe rust/target/release/taxfree.exe
```

Each row reports the median of three new stdio servers. The client initializes MCP, lists tools and waits a second before sampling. The second row does ten isolated version calls before waiting. The client closes stdin and verifies each server exits. RSS includes shared resident pages. USS measures resident pages unique to that server. No log retention or working-set trimming is enabled.

On the first local Windows run, the Go 0.3.0 release build used 3.44 MiB USS after initialization and 6.61 MiB after ten calls. Compare both builds on the same host. A long-running client with retained output can have a different footprint.
