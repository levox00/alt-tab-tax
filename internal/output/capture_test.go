package output

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"
)

func render(profile Profile, mode, s string, limit, chunk int) (string, bool) {
	c := New(profile, mode)
	for len(s) > 0 {
		n := min(chunk, len(s))
		c.Write([]byte(s[:n]))
		s = s[n:]
	}
	return c.Preview(limit)
}

func TestCommandProfiles(t *testing.T) {
	for _, tc := range []struct {
		cmd     string
		profile Profile
		routine string
	}{
		{"go.exe test ./...", Go, "ok  \tfoo/bar"},
		{"cargo test", Cargo, "test check_123 ... ok"},
		{"node npm-cli.js run build", JS, "PASS tests/one.js"},
		{"npm test", JS, "✓ spec"},
		{"python3 -m pytest", Python, "test_x.py::test_pass PASSED [ 89%]"},
		{"git fetch", Git, "Receiving objects: 80%"},
		{"git diff", Plain, ""},
		{"git status --porcelain", Plain, ""},
		{"go test -json", Plain, ""},
		{"cargo check --message-format=json", Plain, ""},
		{"node app.js", Plain, ""},
		{"python example.py", Plain, ""},
		{"cmd.exe /c npm test", Plain, ""},
	} {
		argv := strings.Fields(tc.cmd)
		p := Detect(argv[0], argv[1:])
		if p != tc.profile || (tc.routine != "" && !p.routine(tc.routine)) {
			t.Errorf("%s: profile %d, routine %q", tc.cmd, p, tc.routine)
		}
	}
}

func TestMiddleWithoutErrorKeyword(t *testing.T) {
	for _, at := range []int{0, 5000, 9999} {
		var b strings.Builder
		for i := 0; i < 10000; i++ {
			if i == at {
				b.WriteString("cart.ts:82 expected 19.99, received 24.99\n")
				continue
			}
			fmt.Fprintf(&b, "PASS tests/example%05d.js\n", i)
		}
		b.WriteString("Tests: 1 failed, 9999 passed\n")
		input := b.String()
		got, cut := render(JS, "auto", input, SmartBytes, 257)
		if !cut || !strings.Contains(got, "cart.ts:82 expected 19.99, received 24.99") || len(got) > 180 || !strings.HasSuffix(got, "Tests: 1 failed, 9999 passed\n") {
			t.Fatalf("bad preview: %.200s", got)
		}
		t.Logf("failure %d: %d bytes -> %d bytes", at, len(input), len(got))
	}
}

func TestContext(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 30000; i++ {
		if i == 10000 {
			b.WriteString("config.toml\nerror: cannot parse\n  at 44\n  expected string\n")
		}
		fmt.Fprintf(&b, "not a routine line %d\n", i)
	}
	b.WriteString("done\n")
	got, cut := render(Go, "auto", b.String(), 1024, 113)
	if !cut || !strings.Contains(got, "config.toml\nerror: cannot parse\n  at 44\n  expected string") || !strings.HasSuffix(got, "done\n") || len(got) > 1024 {
		t.Fatal(got)
	}
}

func TestPreserve(t *testing.T) {
	for _, s := range []string{"\n {\"hello\":1}\n" + strings.Repeat("PASS data\n", 200), "[1,2,3]\n" + strings.Repeat("[1,2,3]\n", 500), "diff --git a b\n" + strings.Repeat("+code\n", 200), "PASS ok\r\nPASS ok\r\n"} {
		got, cut := render(JS, "auto", s, MaxBytes, 1)
		if cut || got != s {
			t.Fatalf("rewrote %.30q", s)
		}
	}
	data := strings.Repeat("PASS source\n", 500)
	for _, p := range []Profile{Plain, JS} {
		mode := "auto"
		if p == JS {
			mode = "raw"
		}
		if got, cut := render(p, mode, data, MaxBytes, 3); got != data || cut {
			t.Fatal("data changed")
		}
	}
}

func TestRepeatedAndProgress(t *testing.T) {
	s := "10% done\r20% done\r" + strings.Repeat("\x1b[33mwarning: 失敗 🎮\x1b[0m\r\n", 500) + "100% done"
	for _, chunk := range []int{1, 2, 17, 8192} {
		got, cut := render(Build, "smart", s, 512, chunk)
		if !cut || got != "[2 routine lines]\nwarning: 失敗 🎮\n[repeated 499 more times]\n100% done\n" {
			t.Fatalf("chunk %d %q", chunk, got)
		}
	}
}

func TestBounds(t *testing.T) {
	s := "x" + strings.Repeat("🎮", MaxBytes) + "!end"
	for _, mode := range []string{"auto", "raw", "smart"} {
		for _, n := range []int{0, 1, 7, 32, 128, 1025, MaxBytes} {
			got, cut := render(Go, mode, s, n, 4095)
			if !cut || len(got) > n || !utf8.ValidString(got) || strings.Contains(got, "�") {
				t.Fatalf("%s limit %d length %d", mode, n, len(got))
			}
			if mode == "raw" && !strings.HasPrefix(s, got) {
				t.Fatal("not a prefix")
			}
			if mode != "raw" && n >= 7 && !strings.HasSuffix(got, "!end") {
				t.Fatal("tail lost")
			}
		}
	}
	if got, _ := render(Plain, "auto", "\xff\x01", MaxBytes, 1); got != "�\x01" {
		t.Fatal("invalid utf8")
	}
}

func FuzzChunking(f *testing.F) {
	f.Add("PASS one\r\nPASS two\rWARN foo\nWARN foo\n", uint16(120))
	f.Add("🎮\xff", uint16(1))
	f.Fuzz(func(t *testing.T, s string, b uint16) {
		got, c := render(JS, "smart", s, int(b), 1)
		want, d := render(JS, "smart", s, int(b), max(1, len(s)))
		if got != want || c != d || len(got) > int(b) || !utf8.ValidString(got) {
			t.Fatalf("chunking or budget: %q / %q", got, want)
		}
	})
}
