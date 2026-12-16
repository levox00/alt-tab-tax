package isolation

import "os/exec"

const Description = "Run a Linux command without the inherited X11, Wayland or session bus connection."

func platformCommand(path string, argv []string) *exec.Cmd {
	cmd := exec.Command(path, argv[1:]...)
	cmd.Args[0] = argv[0]
	return cmd
}
