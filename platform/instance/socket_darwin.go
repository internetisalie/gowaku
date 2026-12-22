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
	cred, err := unix.GetsockoptXucred(fd, unix.SOL_LOCAL, unix.LOCAL_PEERCRED)
	return err == nil && int(cred.Uid) == os.Geteuid()
}

// Listen claims id or returns just the address when it is taken.
func Listen(id string) (string, *net.UnixListener, func(), error) {
	dir := fmt.Sprintf("/tmp/gowaku-%d", os.Geteuid())
	if err := os.Mkdir(dir, 0700); err != nil && !errors.Is(err, os.ErrExist) {
		return "", nil, nil, err
	}
	var st unix.Stat_t
	if err := unix.Lstat(dir, &st); err != nil {
		return "", nil, nil, err
	}
	if st.Mode&unix.S_IFMT != unix.S_IFDIR || st.Mode&077 != 0 || int(st.Uid) != os.Geteuid() {
		return "", nil, nil, errors.New("gowaku: unsafe instance directory")
	}
	addr := fmt.Sprintf("%s/%x", dir, sha256.Sum256([]byte(id)))
	// Only the lock holder can remove a socket left by a crashed owner.
	lock, err := os.OpenFile(addr+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return "", nil, nil, err
	}
	if err := unix.Flock(int(lock.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		_ = lock.Close() //nolint:errcheck // the lock file is never written
		if errors.Is(err, unix.EWOULDBLOCK) {
			return addr, nil, nil, nil
		}
		return "", nil, nil, err
	}
	if err := os.Remove(addr); err != nil && !errors.Is(err, os.ErrNotExist) {
		_ = lock.Close() //nolint:errcheck // the lock file is never written
		return "", nil, nil, err
	}
	l, err := net.ListenUnix("unix", &net.UnixAddr{Name: addr, Net: "unix"})
	if err != nil {
		_ = lock.Close() //nolint:errcheck // the lock file is never written
		return "", nil, nil, err
	}
	return addr, l, func() {
		_ = l.Close()    //nolint:errcheck // no outstanding writes
		_ = lock.Close() //nolint:errcheck // release the lock last
	}, nil
}
