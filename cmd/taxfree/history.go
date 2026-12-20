package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/levox00/alt-tab-tax/internal/output"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	maxSavedStream = 4 << 20
	maxEntries     = 4
	lifetime       = 10 * time.Minute
)

// Overflow drops the whole snapshot. Never offer an incomplete log as a
// baseline or let opt-in history grow with an unbounded stream.
type recording struct {
	bytes.Buffer
	overflow bool
}

func (r *recording) Write(p []byte) (int, error) {
	if !r.overflow && r.Len()+len(p) <= maxSavedStream {
		return r.Buffer.Write(p)
	}
	r.overflow = true
	r.Buffer = bytes.Buffer{}
	return len(p), nil
}

type snapshot struct {
	command         [32]byte
	out, diagnostic string
}

func commandKey(r request) [32]byte {
	b, _ := json.Marshal([]any{r.Program, r.Args, r.Cwd})
	return sha256.Sum256(b)
}

type entry struct {
	id      string
	data    snapshot
	timer   *time.Timer
	expires time.Time
}

// One history per stdio server. No disk, file path input, implicit lookup
// by project name, or list endpoint.
type history struct {
	mu    sync.Mutex
	items []entry
}

func (h *history) remove(i int) {
	h.items[i].timer.Stop()
	copy(h.items[i:], h.items[i+1:])
	h.items[len(h.items)-1] = entry{}
	h.items = h.items[:len(h.items)-1]
}

func (h *history) put(data snapshot) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	id := rand.Text()
	if len(h.items) == maxEntries {
		h.remove(0)
	}
	timer := time.AfterFunc(lifetime, func() { h.forget(id) })
	h.items = append(h.items, entry{id, data, timer, time.Now().Add(lifetime)})
	return id
}

func (h *history) forget(id string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for i, e := range h.items {
		if e.id == id {
			h.remove(i)
			return
		}
	}
}

func (h *history) get(id string) (snapshot, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for i, e := range h.items {
		if e.id == id {
			if time.Now().Before(e.expires) {
				return e.data, nil
			}
			h.remove(i)
			break
		}
	}
	return snapshot{}, errors.New("output_id unavailable in this session (expired, evicted or unknown)")
}

type pageRequest struct {
	ID     string `json:"output_id" jsonschema:"ID returned when retain_output was enabled."`
	Stream string `json:"stream" jsonschema:"stdout or stderr."`
	Offset int    `json:"offset,omitempty" jsonschema:"UTF-8 byte offset. Start at zero and follow next_offset."`
	Limit  int    `json:"limit,omitempty" jsonschema:"Page bytes from 4 to 65536. Default 4096."`
}

type page struct {
	Text string `json:"text"`
	Next int    `json:"next_offset"`
	End  bool   `json:"eof"`
}

func (h *history) read(_ context.Context, _ *mcp.CallToolRequest, r pageRequest) (*mcp.CallToolResult, page, error) {
	data, err := h.get(r.ID)
	if err != nil {
		return nil, page{}, err
	}
	var s string
	switch r.Stream {
	case "stdout":
		s = data.out
	case "stderr":
		s = data.diagnostic
	default:
		return nil, page{}, errors.New("stream must be stdout or stderr")
	}
	if r.Limit == 0 {
		r.Limit = 4096
	}
	if r.Limit < 4 || r.Limit > output.MaxBytes || r.Offset < 0 || r.Offset > len(s) || (r.Offset < len(s) && !utf8.RuneStart(s[r.Offset])) {
		return nil, page{}, errors.New("use a UTF-8 byte boundary and a limit of 4..65536")
	}
	end := min(len(s), r.Offset+r.Limit)
	for end < len(s) && !utf8.RuneStart(s[end]) {
		end--
	}
	return nil, page{s[r.Offset:end], end, end == len(s)}, nil
}

// A linear-time, line-aligned replacement span avoids quadratic diff
// behavior and never confuses a moved error with an unchanged run.
func changes(old, now string) string {
	if now == old {
		return "[unchanged]\n"
	}
	a, b := old, now
	first := 1
	for len(a) > 0 && len(b) > 0 {
		x, xrest, _ := strings.Cut(a, "\n")
		y, yrest, _ := strings.Cut(b, "\n")
		if x != y || (len(a) == len(x)) != (len(b) == len(y)) {
			break
		}
		first++
		a, b = xrest, yrest
	}
	for len(a) > 0 && len(b) > 0 {
		i := strings.LastIndexByte(a[:len(a)-1], '\n') + 1
		j := strings.LastIndexByte(b[:len(b)-1], '\n') + 1
		if a[i:] != b[j:] {
			break
		}
		a, b = a[:i], b[:j]
	}
	return fmt.Sprintf("[from line %d: replaced %d bytes with %d]\n%s", first, len(a), len(b), b)
}

type stream struct {
	view *output.Capture
	log  *recording
}

func (s *stream) writer(retain bool) io.Writer {
	if !retain {
		return s.view
	}
	s.log = new(recording)
	return io.MultiWriter(s.view, s.log)
}

func (s *stream) compare(old, now string) {
	if old == "" && now == "" {
		return
	}
	v := output.New(output.Plain, "auto")
	_, _ = io.WriteString(v, changes(old, now))
	s.view = v
}
