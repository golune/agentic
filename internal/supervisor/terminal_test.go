package supervisor

import (
	"github.com/golune/agentic/internal/session"
	"strings"
	"testing"
)

func TestHistoryWhileDetached(t *testing.T) {
	c, other := &client{}, &client{}
	h := hub{clients: map[*client]bool{c: true, other: true}}
	p := &process{terminal: newTerminal(12, 2, 4)}
	defer func() { _ = p.vt.Close() }()
	p.ID = "one"
	write := func(s string) { h.writeTerminal(p, []byte(s)) }
	frame := func(view *client) session.Snapshot {
		var f session.Snapshot
		p.frame(&f, view.position(p.ID))
		return f
	}
	write("A\r\nB\r\nC\r\nD")
	p.scroll(c, 1)
	write("\r\nE\r\nF")
	if f := frame(c); f.Offset != 3 || !f.Unread || !strings.HasPrefix(f.Lines[0], "B") || f.CursorVisible {
		t.Fatal(f)
	}
	if f := frame(other); f.Offset != 0 || f.Unread || !strings.HasPrefix(f.Lines[0], "E") {
		t.Fatal(f)
	}
	write("\r\nG\r\nH")
	if f := frame(c); f.Offset != 4 || !strings.HasPrefix(f.Lines[0], "C") {
		t.Fatal(f)
	}
	p.scroll(c, -20)
	write("\x1b[?1049h\x1b[?1003h\x1b[Hmenu")
	if f := frame(c); f.Unread || !f.Alternate || !f.MouseReporting || !f.AllMotion || !strings.Contains(f.Lines[0], "menu") {
		t.Fatal(f)
	}
	p.scroll(c, 1)
	if f := frame(c); f.Lines[1] != "" || !strings.HasPrefix(f.Lines[0], "F") {
		t.Fatal(f)
	}
	write("\x1b[?1003l\x1b[?1049l")
	if f := frame(c); f.Alternate || f.MouseReporting || !strings.HasPrefix(f.Lines[1], "G") {
		t.Fatal(f)
	}
}
