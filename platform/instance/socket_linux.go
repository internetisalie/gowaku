// Package instance owns the platform-specific socket for a running application.
package instance

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"net"
	"os"

	"golang.org/x/sys/unix"
)

// SameUser checks the kernel credentials of a connected socket.
func SameUser(fd int) bool {
	cred, err := unix.GetsockoptUcred(fd, unix.SOL_SOCKET, unix.SO_PEERCRED)
	return err == nil && int(cred.Uid) == os.Geteuid()
}

// Listen claims id or returns just the address when it is taken.
func Listen(id string) (string, *net.UnixListener, func(), error) {
	addr := fmt.Sprintf("@gowaku-%d-%x", os.Geteuid(), sha256.Sum256([]byte(id)))
	l, err := net.ListenUnix("unix", &net.UnixAddr{Name: addr, Net: "unix"})
	if errors.Is(err, unix.EADDRINUSE) {
		return addr, nil, nil, nil
	}
	if err != nil {
		return "", nil, nil, err
	}
	return addr, l, func() { _ = l.Close() }, nil //nolint:errcheck // no outstanding writes
}
