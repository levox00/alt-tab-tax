package main

import (
	"github.com/levox00/alt-tab-tax/internal/output"
	"strings"
	"testing"
	"time"
)

func TestHistoryScope(t *testing.T) {
	var h, other history
	id := h.put(snapshot{out: "a🎮z", diagnostic: "error"})
	if _, err := other.get(id); err == nil {
		t.Fatal("shared between servers")
	}
	_, p, err := h.read(t.Context(), nil, pageRequest{id, "stdout", 0, 4})
	if err != nil || p.Text != "a" || p.Next != 1 || p.End {
		t.Fatal(p, err)
	}
	_, p, err = h.read(t.Context(), nil, pageRequest{id, "stdout", 1, 5})
	if err != nil || p.Text != "🎮z" || !p.End {
		t.Fatal(p, err)
	}
	for _, r := range []pageRequest{{id, "stdout", 2, 4}, {id, "stderr", -1, 4}, {id, "stderr", 0, 65537}, {id, "file", 0, 4}} {
		if _, _, err = h.read(t.Context(), nil, r); err == nil {
			t.Fatal("bad page accepted")
		}
	}
	for range maxEntries {
		h.put(snapshot{})
	}
	if _, err = h.get(id); err == nil {
		t.Fatal("missing eviction")
	}
	h.mu.Lock()
	id = h.items[0].id
	h.items[0].expires = time.Now().Add(-1)
	h.mu.Unlock()
	if _, err = h.get(id); err == nil {
		t.Fatal("missing expiry")
	}
}

func TestHistoryBound(t *testing.T) {
	var r recording
	r.Write(make([]byte, maxSavedStream))
	r.Write([]byte("x"))
	r.Write([]byte("end"))
	if !r.overflow || r.Len() != 0 {
		t.Fatal("partial history")
	}
}

func TestDelta(t *testing.T) {
	for _, tc := range []struct{ a, b, want string }{
		{"x", "x", "[unchanged]\n"},
		{"before\nfoo\nafter\n", "before\nbar\nafter\n", "[from line 2: replaced 4 bytes with 4]\nbar\n"},
		{"one\ntwo\n", "one\n", "[from line 2: replaced 4 bytes with 0]\n"},
		{"one", "one\n", "[from line 1: replaced 3 bytes with 4]\none\n"},
		{"", "x", "[from line 1: replaced 0 bytes with 1]\nx"},
	} {
		if s := changes(tc.a, tc.b); s != tc.want {
			t.Fatalf("delta %q", s)
		}
	}
}

func TestBudget(t *testing.T) {
	a, b := output.New(output.Plain, ""), output.New(output.Plain, "")
	a.Write([]byte(strings.Repeat("a", 1024)))
	b.Write([]byte("fatal"))
	var r response
	r.preview(128, a, b)
	if !r.OutCut || r.ErrCut || !r.Truncated || r.Stderr != "fatal" || len(r.Stdout) != 123 {
		t.Fatal(r)
	}
}
