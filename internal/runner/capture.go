package runner

import (
	"regexp"
	"sync"
)

// CaptureCap is the most bytes kept of one stream (SPEC section 6). Bytes past it are counted and
// dropped, and the cut is recorded.
const CaptureCap = 1 << 20

// HeadBytes is the size of the head: the first bytes of the agent view an agent is sure to read
// (SPEC section 5).
const HeadBytes = 200

// capture keeps the first max bytes written to it and counts the rest.
type capture struct {
	mu    sync.Mutex
	max   int
	buf   []byte
	total int
}

func newCapture(max int) *capture { return &capture{max: max} }

func (c *capture) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.total += len(p)
	if room := c.max - len(c.buf); room > 0 {
		c.buf = append(c.buf, p[:min(room, len(p))]...)
	}
	return len(p), nil
}

func (c *capture) bytes() []byte { return c.buf }
func (c *capture) cut() bool     { return c.total > len(c.buf) }

// ansiRe matches ANSI escape sequences: CSI sequences, OSC sequences ended by BEL or ESC \, and
// two-byte escapes.
var ansiRe = regexp.MustCompile("\x1b\\[[0-?]*[ -/]*[@-~]|\x1b\\][^\x07\x1b]*(?:\x07|\x1b\\\\)|\x1b[@-Z\\\\-_]")

// StripANSI removes ANSI escape sequences from b.
func StripANSI(b []byte) []byte { return ansiRe.ReplaceAll(b, nil) }

// Head returns the head of an agent view whose root is already $ROOT: ANSI escapes removed, then
// the first HeadBytes bytes.
func Head(view []byte) []byte {
	h := StripANSI(view)
	if len(h) > HeadBytes {
		h = h[:HeadBytes]
	}
	return append([]byte(nil), h...)
}
