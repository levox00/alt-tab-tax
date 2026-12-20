package output

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	MaxBytes   = 64 << 10
	SmartBytes = 8 << 10
	maxLine    = 32 << 10
)

// Keep a bounded prefix and rolling suffix even for a single unterminated
// line. Amortize copies when the child writes one byte at a time.
type window struct {
	head, tail []byte
	total      int64
}

func (w *window) add(b []byte) {
	w.total += int64(len(b))
	n := min(len(b), MaxBytes-len(w.head))
	w.head = append(w.head, b[:n]...)
	b = b[n:]
	if len(b) >= MaxBytes {
		w.tail = append(w.tail[:0], b[len(b)-MaxBytes:]...)
		return
	}
	w.tail = append(w.tail, b...)
	if len(w.tail) > 2*MaxBytes {
		w.tail = append(w.tail[:0], w.tail[len(w.tail)-MaxBytes:]...)
	}
}

func prefix(s string, n int) string {
	if n >= len(s) {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

func suffix(s string, n int) string {
	if n >= len(s) {
		return s
	}
	i := len(s) - n
	for i < len(s) && !utf8.RuneStart(s[i]) {
		i++
	}
	return s[i:]
}

func clean(s []byte) string { return strings.ToValidUTF8(string(s), "�") }

func (w *window) view(limit int, headOnly bool) (string, bool) {
	head := w.head
	if len(w.tail) > 0 {
		i := len(head) - 1
		for i > 0 && !utf8.RuneStart(head[i]) {
			i--
		}
		if !utf8.FullRune(head[i:]) {
			head = head[:i]
		}
	}
	first := clean(head)
	if w.total <= MaxBytes && len(first) <= limit {
		return first, false
	}
	if headOnly {
		return prefix(first, limit), true
	}
	last := first
	if len(w.tail) > 0 {
		if len(w.tail) >= limit {
			// Decode before trimming to avoid creating an invalid leading rune.
			last = clean(w.tail)
		} else {
			last = clean(append(bytes.Clone(w.head), w.tail...))
		}
	}
	const gap = "\n[...]\n"
	if limit < 32 {
		return suffix(last, limit), true
	}
	n := (limit - len(gap)) / 3
	return prefix(first, n) + gap + suffix(last, limit-len(gap)-n), true
}

var (
	colors  = regexp.MustCompile(`\x1b\[[0-9;:]*m`)
	problem = regexp.MustCompile(`(?i)\b(error[0-9]*|fatal|panic|fail(ed|ure|ures)?|traceback|exception|assertionerror|warn(ing)?|denied|npm err!)\b|:\d+:\d+:|^--- FAIL:|^×`)
	// JSON arrays can start with whitespace, a scalar or a container.
	jsonStart = regexp.MustCompile(`^(\{|\[\s*($|[0-9"{\[\]-]|true|false|null))`)
	progress  = regexp.MustCompile(`^(\[[#=>. -]+\]\s*)?\d{1,3}%(\s|$)`)
)

// Capture owns one stream. No backpressure from the preview size, and
// no cross-stream lock is necessary for os/exec's two pipe readers.
type Capture struct {
	profile                                       Profile
	mode                                          string
	raw, compact, diagnostics                     window
	line                                          []byte
	pendingCR, oversized, data, changed, finished bool
	previous                                      string
	copies, folded, after                         int
	context                                       [2]string
	lines, lastIncluded                           int
}

func New(profile Profile, mode string) *Capture {
	if mode == "raw" {
		profile = Plain
	}
	if mode == "smart" && profile == Plain {
		profile = Build
	}
	return &Capture{profile: profile, mode: mode}
}

func (c *Capture) Smart() bool { return c.profile != Plain && !c.data }

func (c *Capture) Write(b []byte) (int, error) {
	n := len(b)
	c.raw.add(b)
	if !c.Smart() {
		return n, nil
	}
	for len(b) > 0 {
		if c.pendingCR {
			c.pendingCR = false
			crlf := b[0] == '\n'
			c.endLine(!crlf)
			if crlf {
				b = b[1:]
				continue
			}
		}
		i := bytes.IndexAny(b, "\r\n")
		if i < 0 {
			i = len(b)
		}
		if len(c.line)+i > maxLine {
			c.oversized = true
		}
		if !c.oversized {
			c.line = append(c.line, b[:i]...)
		}
		if i == len(b) {
			break
		}
		if b[i] == '\r' {
			c.pendingCR = true
		} else {
			c.endLine(false)
		}
		b = b[i+1:]
	}
	return n, nil
}

func (c *Capture) endLine(redraw bool) {
	if c.oversized {
		// Avoid guessing about machine data that begins with one huge line.
		// Later giant lines must not disable diagnostics in an existing build.
		c.oversized = false
		if c.lines == 0 {
			c.data = true
		} else {
			c.line = append(c.line[:0], "[oversized line omitted]"...)
			c.changed = true
		}
	}
	if c.data {
		c.line = nil
		return
	}
	line := string(c.line)
	c.line = c.line[:0]
	if strings.Contains(line, "\x1b[") {
		line = colors.ReplaceAllString(line, "")
	}
	s := strings.TrimSpace(line)
	if strings.ContainsRune(line, 0) || c.lines == 0 && (strings.HasPrefix(s, "diff --git ") ||
		jsonStart.MatchString(s) && !progress.MatchString(s)) {
		c.data = true
		return
	}
	if c.lines == 0 && s == "" {
		return
	}
	diagnostic := problem.MatchString(s)
	if c.copies == 0 || c.previous != line {
		c.lines++
		c.remember(line, diagnostic || strings.HasPrefix(s, "at ") || strings.HasPrefix(s, "File \""))
	}
	if !diagnostic && (c.profile.routine(s) || progress.MatchString(s) && (redraw || strings.HasPrefix(s, "["))) {
		c.flushCopies()
		c.folded++
		c.changed = true
		return
	}
	c.flushFold()
	if c.copies > 0 && c.previous == line {
		c.copies++
		c.changed = true
		return
	}
	c.flushCopies()
	c.previous = line
	c.copies = 1
}

// Keep diagnostic neighborhoods separately so a noisy failure in the
// middle survives even when the compact view itself overflows.
func (c *Capture) remember(line string, hit bool) {
	if hit || c.after > 0 {
		start := c.lines
		if hit {
			start = max(1, c.lines-2)
			c.after = 4
		}
		start = max(start, c.lastIncluded+1)
		if start > c.lastIncluded+1 {
			c.diagnostics.add([]byte("[...]\n"))
		}
		for i := start; i < c.lines; i++ {
			c.diagnostics.add([]byte(c.context[i%2] + "\n"))
		}
		c.diagnostics.add([]byte(line + "\n"))
		c.lastIncluded = c.lines
		c.after--
	}
	c.context[c.lines%2] = line
}

func (c *Capture) flushCopies() {
	if c.copies == 0 {
		return
	}
	c.compact.add([]byte(c.previous + "\n"))
	if c.copies > 1 {
		c.compact.add([]byte(fmt.Sprintf("[repeated %d more times]\n", c.copies-1)))
	}
	c.copies = 0
}

func (c *Capture) flushFold() {
	if c.folded > 0 {
		c.compact.add([]byte(fmt.Sprintf("[%d routine lines]\n", c.folded)))
		c.folded = 0
	}
}

func (c *Capture) finish() {
	if c.finished {
		return
	}
	c.finished = true
	if c.pendingCR || len(c.line) > 0 || c.oversized {
		c.endLine(c.pendingCR)
	}
	c.flushCopies()
	c.flushFold()
}

// Preview never exceeds limit bytes, including any omission markers.
func (c *Capture) Preview(limit int) (string, bool) {
	c.finish()
	limit = max(0, min(MaxBytes, limit))
	raw, cut := c.raw.view(limit, c.mode == "raw")
	if !c.Smart() || (!cut && c.mode != "smart" && c.raw.total <= 1024) {
		return raw, cut
	}
	if c.changed && c.compact.total < c.raw.total && c.compact.total <= int64(limit) {
		s, _ := c.compact.view(limit, false)
		return s, true
	}
	if cut && c.diagnostics.total > 0 && limit >= 64 {
		const marker = "[...]\n"
		tailSize := min(768, limit/4)
		excerpt, _ := c.diagnostics.view(limit-len(marker)-tailSize, false)
		return excerpt + marker + suffix(raw, tailSize), true
	}
	if cut && c.changed && c.compact.total < c.raw.total {
		s, _ := c.compact.view(limit, false)
		return s, true
	}
	return raw, cut
}
