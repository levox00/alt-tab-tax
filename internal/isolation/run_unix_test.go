//go:build darwin || linux

package isolation

import (
	"os"
	"strings"
	"testing"
)

func TestHeadlessEnv(t *testing.T) {
	hide := []string{"DISPLAY", "WAYLAND_DISPLAY", "WAYLAND_SOCKET", "XAUTHORITY", "MIR_SOCKET",
		"DESKTOP_STARTUP_ID", "XDG_ACTIVATION_TOKEN", "DBUS_STARTER_ADDRESS",
		"DBUS_STARTER_BUS_TYPE", "SESSION_MANAGER"}
	for _, k := range hide {
		t.Setenv(k, "parent")
	}
	t.Setenv("DISPLAY_NAME", "ordinary=value")
	t.Setenv("XDG_RUNTIME_DIR", "/run/parent")
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path=/run/parent/bus")
	t.Setenv("BROWSER", "open")

	got := map[string]string{}
	for _, entry := range headlessEnv("/tmp/private") {
		k, v, _ := strings.Cut(entry, "=")
		if _, exists := got[k]; exists {
			t.Fatalf("duplicate key %s", k)
		}
		got[k] = v
	}
	for _, k := range hide {
		if _, present := got[k]; present || os.Getenv(k) != "parent" {
			t.Errorf("%s leaked or parent was changed", k)
		}
	}
	for k, want := range map[string]string{
		"DISPLAY_NAME":             "ordinary=value",
		"XDG_RUNTIME_DIR":          "/tmp/private",
		"DBUS_SESSION_BUS_ADDRESS": "unix:path=/dev/null",
		"BROWSER":                  "/usr/bin/false",
	} {
		if got[k] != want {
			t.Errorf("%s: got %q, want %q", k, got[k], want)
		}
	}
}
