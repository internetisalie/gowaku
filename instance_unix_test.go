//go:build linux || darwin

package gowaku

import (
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/bankai-tensei/gowaku/internal/testutil"
	"github.com/bankai-tensei/gowaku/platform/instance"
)

func TestInstanceLaunch(t *testing.T) {
	name := t.TempDir()
	t.Setenv("XDG_ACTIVATION_TOKEN", "first")
	owner, err := SingleInstance(name)
	if err != nil || owner == nil {
		t.Fatalf("first launch: %v", err)
	}
	defer owner.Close()
	if _, ok := os.LookupEnv("XDG_ACTIVATION_TOKEN"); ok {
		t.Fatal("activation token would be inherited")
	}
	p, b := newFakes(t)
	p.script = []func(){closeWindow(p, 1)}
	if err := run(p, b, testutil.NewShaper(t), App{Home: counter{}, Instance: owner}); err != nil {
		t.Fatal(err)
	}
	if got := p.windows[1].activations; got != 1 {
		t.Fatalf("initial activations: %d", got)
	}
	if other, err := claimInstance(name, "", 100*time.Millisecond); other != nil || err == nil {
		t.Fatalf("owner released before shutdown: %v", err)
	}
}

func TestInstanceWaitsForWindowAndAcknowledgment(t *testing.T) {
	name := t.TempDir()
	addr, l, release, err := instance.Listen(name)
	if err != nil || l == nil {
		t.Fatalf("listen: %v", err)
	}
	defer release()
	c, err := net.DialTimeout("unix", addr, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close() //nolint:errcheck // the reply determines success
	if err := c.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Write([]byte{0, 1, 'a'}); err != nil {
		t.Fatal(err)
	}
	requests := make(chan string, 2)
	stop := serveInstance(l, func(token string, reply func(bool)) {
		requests <- token
		reply(true)
	})
	defer stop()
	var buf [1]byte
	if _, err := c.Read(buf[:]); err != nil || buf[0] != 1 {
		t.Fatalf("queued request: %v", err)
	}
	if got := <-requests; got != "a" {
		t.Fatal(got)
	}
	next, err := claimInstance(name, "second", 3*time.Second)
	if err != nil || next != nil {
		t.Fatalf("second launch: %v", err)
	}
	if got := <-requests; got != "second" {
		t.Fatal(got)
	}
}

func TestInstanceRejectsOversizeAndRecoversAfterClose(t *testing.T) {
	name := t.TempDir()
	if _, err := claimInstance(name, strings.Repeat("x", maxActivationToken+1), time.Second); err == nil {
		t.Fatal("oversize token accepted")
	}
	for range 2 {
		owner, err := claimInstance(name, "", time.Second)
		if err != nil || owner == nil {
			t.Fatalf("claim: %v", err)
		}
		owner.Close()
	}
}
