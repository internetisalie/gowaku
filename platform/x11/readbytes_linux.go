package x11

import (
	"bytes"
	"errors"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"golang.org/x/sys/unix"

	"github.com/bankai-tensei/gowaku/platform"
)

// clipboardIdle is how long the owner of the clipboard may stay silent, before
// the first answer and between the pieces of an INCR transfer.
const clipboardIdle = 2 * time.Second

// ClipboardReader implements platform.ClipboardBytes. The read runs on a
// connection of its own with a window of its own, as xclip does, so that it
// shares no state with the connection of the UI goroutine. When this window
// owns the clipboard, the UI goroutine answers the request in its event loop
// as it does for any other program.
func (w *Window) ClipboardReader(mime string, limit int) func() ([]byte, error) {
	// A copy of the table of functions, which is read only.
	x := w.platform.x
	return func() ([]byte, error) { return readSelectionBytes(&x, mime, limit) }
}

// conn is a connection of its own to the server, used by one goroutine. The
// arguments of the C calls must stay on the heap and alive until the call ends,
// which keep does; the package's own ptr belongs to the UI goroutine.
type conn struct {
	x    *xlib
	d    Display
	keep []unsafe.Pointer
	ev   *XEvent
}

// p returns the address of v for a call.
func (c *conn) p(v unsafe.Pointer) uintptr {
	c.keep = append(c.keep, v)
	return uintptr(v)
}

func (c *conn) call(fn uintptr, args ...uintptr) uintptr {
	r, _, _ := purego.SyscallN(fn, args...)
	c.keep = c.keep[:0]
	return r
}

func (c *conn) atom(name string) Atom {
	b := cstring(name)
	return Atom(c.call(c.x.XInternAtom, uintptr(c.d), c.p(unsafe.Pointer(b)), 0))
}

// property reads and deletes a property of w. A value of more than limit bytes
// is not read whole.
func (c *conn) property(w XID, property Atom, limit int) (value []byte, kind Atom, tooLarge bool) {
	var format int32
	var items, after uintptr
	var data *byte
	// In units of 32 bits; one past the limit is enough to tell.
	longs := uintptr(limit)/4 + 2
	r := c.call(c.x.XGetWindowProperty, uintptr(c.d), uintptr(w), uintptr(property), 0, longs, 1, AnyPropertyType,
		c.p(unsafe.Pointer(&kind)), c.p(unsafe.Pointer(&format)), c.p(unsafe.Pointer(&items)),
		c.p(unsafe.Pointer(&after)), c.p(unsafe.Pointer(&data)))
	if int32(r) != 0 || data == nil {
		return nil, 0, false
	}
	defer c.call(c.x.XFree, uintptr(unsafe.Pointer(data)))
	size := int(items) * int(format) / 8
	if format == 32 {
		size = int(items) * int(unsafe.Sizeof(uintptr(0)))
	}
	if after > 0 || size > limit {
		return nil, kind, true
	}
	return bytes.Clone(unsafe.Slice(data, size)), kind, false
}

// next returns the next event of the connection, waiting up to idle for it.
func (c *conn) next(fd int32, idle time.Duration) (*XEvent, bool) {
	deadline := time.Now().Add(idle)
	for c.call(c.x.XPending, uintptr(c.d)) == 0 {
		left := time.Until(deadline)
		if left <= 0 {
			return nil, false
		}
		fds := []unix.PollFd{{Fd: fd, Events: unix.POLLIN}}
		if _, err := unix.Poll(fds, int(left/time.Millisecond)+1); err != nil && !errors.Is(err, unix.EINTR) {
			return nil, false
		}
	}
	c.call(c.x.XNextEvent, uintptr(c.d), c.p(unsafe.Pointer(c.ev)))
	return c.ev, true
}

// readSelectionBytes asks the owner of the clipboard for its data of MIME type
// mime. It runs on any goroutine.
func readSelectionBytes(x *xlib, mime string, limit int) ([]byte, error) {
	c := &conn{x: x, ev: new(XEvent)}
	c.d = Display(c.call(x.XOpenDisplay, 0))
	if c.d == 0 {
		return nil, platform.ErrClipboardUnavailable
	}
	defer c.call(x.XCloseDisplay, uintptr(c.d))
	screen := c.call(x.XDefaultScreen, uintptr(c.d))
	root := XID(c.call(x.XRootWindow, uintptr(c.d), screen))
	attrs := new(XSetWindowAttributes)
	attrs.BitGravity, attrs.EventMask = NorthWestGravity, PropertyChangeMask
	win := XID(c.call(x.XCreateWindow, uintptr(c.d), uintptr(root), 0, 0, 1, 1, 0,
		CopyFromParent, InputOutput, CopyFromParent, CWBackPixmap|CWBorderPixel|CWBitGravity|CWEventMask, c.p(unsafe.Pointer(attrs))))
	if win == 0 {
		return nil, platform.ErrClipboardUnavailable
	}
	defer c.call(x.XDestroyWindow, uintptr(c.d), uintptr(win))
	fd := int32(c.call(x.XConnectionNumber, uintptr(c.d)))
	clipboard, targets, incr := c.atom("CLIPBOARD"), c.atom("TARGETS"), c.atom("INCR")
	property := c.atom("GOWAKU_READ")

	// What the owner offers: the data may not be there at all.
	list, err := c.convert(win, fd, clipboard, targets, property, incr, 1<<16)
	if err != nil {
		return nil, err
	}
	want := c.atom(mime)
	found := false
	size := int(unsafe.Sizeof(uintptr(0)))
	for i := 0; i+size <= len(list); i += size {
		if Atom(*(*uintptr)(unsafe.Pointer(&list[i]))) == want {
			found = true
		}
	}
	if !found {
		return nil, platform.ErrClipboardEmpty
	}
	return c.convert(win, fd, clipboard, want, property, incr, limit)
}

// convert asks for the clipboard as target, and collects the answer, an INCR
// transfer included, up to limit bytes.
func (c *conn) convert(win XID, fd int32, clipboard, target, property, incr Atom, limit int) ([]byte, error) {
	c.call(c.x.XConvertSelection, uintptr(c.d), uintptr(clipboard), uintptr(target), uintptr(property), uintptr(win), CurrentTime)
	c.call(c.x.XFlush, uintptr(c.d))
	var data []byte
	streaming := false
	for {
		ev, ok := c.next(fd, clipboardIdle)
		if !ok {
			return nil, platform.ErrClipboardTimeout
		}
		header := as[XAnyEvent](ev)
		if header.Window != win {
			continue
		}
		switch ev.Type {
		case SelectionNotify:
			e := as[XSelectionEvent](ev)
			if e.Selection != clipboard || e.Target != target {
				continue
			}
			if e.Property == 0 {
				return nil, platform.ErrClipboardEmpty
			}
			value, kind, big := c.property(win, e.Property, limit)
			switch {
			case big:
				return nil, platform.ErrClipboardTooLarge
			case kind == incr:
				// Deleting the property, which reading did, asks for the first piece.
				streaming = true
			case kind == 0:
				return nil, platform.ErrClipboardEmpty
			default:
				return value, nil
			}
		case PropertyNotify:
			e := as[XPropertyEvent](ev)
			if !streaming || e.Atom != property || e.State != PropertyNewValue {
				continue
			}
			value, _, big := c.property(win, property, limit-len(data))
			if big {
				return nil, platform.ErrClipboardTooLarge
			}
			if len(value) == 0 {
				if len(data) == 0 {
					return nil, platform.ErrClipboardEmpty
				}
				return data, nil
			}
			data = append(data, value...)
		}
	}
}
