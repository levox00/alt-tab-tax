package isolation

import "os/exec"

const Description = "Run a macOS command with WindowServer and Launch Services lookups restricted."

// Keep normal CLI file and network access. Block common window activation
// routes, including /usr/bin/open invoked by a descendant. This narrow
// profile is not a security sandbox. Never retry outside it on failure.
const profile = `(version 1)
(allow default)
(deny mach-lookup
    (global-name "com.apple.windowserver.active")
    (global-name "com.apple.windowserver")
    (global-name "com.apple.coreservices.launchservicesd"))
(deny process-exec
    (literal "/usr/bin/open")
    (literal "/usr/bin/osascript"))`

func platformCommand(path string, argv []string) *exec.Cmd {
	return exec.Command("/usr/bin/sandbox-exec", append([]string{"-p", profile, path}, argv[1:]...)...)
}
