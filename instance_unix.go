//go:build linux || darwin

package gowaku

import (
	"encoding/binary"
	"errors"
	"io"
	"net"
	"os"
	"strings"
	"time"

	"github.com/bankai-tensei/gowaku/platform/instance"
)

const maxActivationToken = 4096

// SingleInstance claims name for this user or activates its existing owner.
// A nil instance and nil error mean the other process acknowledged the request:
// exit without starting the application. Otherwise pass the returned Instance
// to App and defer Close until after saving state. Call once before Run.
func SingleInstance(name string) (*Instance, error) {
	token := os.Getenv("XDG_ACTIVATION_TOKEN")
	if err := os.Unsetenv("XDG_ACTIVATION_TOKEN"); err != nil {
		return nil, err
	}
	return claimInstance(name, token, 10*time.Second)
}

func claimInstance(name, token string, timeout time.Duration) (*Instance, error) {
	if name == "" || len(token) > maxActivationToken || strings.ContainsRune(token, 0) {
		return nil, errors.New("gowaku: invalid instance name or activation token")
	}
	end := time.Now().Add(timeout)
	for time.Now().Before(end) {
		addr, listener, release, err := instance.Listen(name)
		if err != nil {
			return nil, err
		}
		if listener != nil {
			return &Instance{release: release, start: func(h *WindowHandle) func() {
				if token != "" {
					h.ActivateWith(token)
				}
				return serveInstance(listener, func(token string, reply func(bool)) {
					h.app.post(func() {
						if !h.app.alive(h.window) {
							reply(false)
							return
						}
						h.ActivateWith(token)
						reply(true)
					})
				})
			}}, nil
		}
		if forwardActivation(addr, token, end) {
			return nil, nil
		}
		time.Sleep(min(50*time.Millisecond, time.Until(end)))
	}
	return nil, errors.New("gowaku: the running instance did not respond")
}

// Authenticate the listener too: abstract socket names are public on Linux.
func sameUser(c *net.UnixConn) bool {
	raw, err := c.SyscallConn()
	if err != nil {
		return false
	}
	ok := false
	err = raw.Control(func(fd uintptr) { ok = instance.SameUser(int(fd)) })
	return err == nil && ok
}

func forwardActivation(addr, token string, end time.Time) bool {
	conn, err := net.DialTimeout("unix", addr, time.Until(end))
	if err != nil {
		return false
	}
	defer conn.Close() //nolint:errcheck // the reply determines success
	if !sameUser(conn.(*net.UnixConn)) || conn.SetDeadline(end) != nil {
		return false
	}
	buf := binary.BigEndian.AppendUint16(nil, uint16(len(token)))
	if _, err := conn.Write(append(buf, token...)); err != nil {
		return false
	}
	var ack [1]byte
	_, err = io.ReadFull(conn, ack[:])
	return err == nil && ack[0] == 1
}

// The kernel queues launches before the window opens. Process one at a time,
// with a bounded frame and deadline. Stop accepting before the platform exits,
// retaining ownership until Close.
func serveInstance(l *net.UnixListener, activate func(string, func(bool))) func() {
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		for {
			c, err := l.AcceptUnix()
			if err != nil {
				return
			}
			handleActivation(c, stop, activate)
			_ = c.Close() //nolint:errcheck // the request has ended
		}
	}()
	return func() {
		close(stop)
		_ = l.SetDeadline(time.Now()) //nolint:errcheck // wake Accept unless already closed
		<-done
	}
}

func handleActivation(c *net.UnixConn, stop <-chan struct{}, activate func(string, func(bool))) {
	if !sameUser(c) || c.SetDeadline(time.Now().Add(time.Second)) != nil {
		return
	}
	var size uint16
	if binary.Read(c, binary.BigEndian, &size) != nil || size > maxActivationToken {
		return
	}
	token := make([]byte, size)
	if _, err := io.ReadFull(c, token); err != nil || strings.ContainsRune(string(token), 0) {
		return
	}
	ack := make(chan bool, 1)
	activate(string(token), func(ok bool) { ack <- ok })
	select {
	case ok := <-ack:
		if ok {
			_, _ = c.Write([]byte{1}) //nolint:errcheck // the caller has gone away
		}
	case <-stop:
	case <-time.After(time.Second):
	}
}
