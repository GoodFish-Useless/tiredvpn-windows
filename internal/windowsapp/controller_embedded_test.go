package windowsapp

import (
	"context"
	"errors"
	"testing"
	"time"
)

func clientRunForTest(ctx context.Context) error {
	// Deliberately a closed local port as the server: proxy mode does not dial
	// until a client request arrives, and we only exercise the shutdown path.
	// The test passes if the embedded core returns on cancellation instead of
	// calling os.Exit and taking the desktop process down with it.
	done := make(chan error, 1)
	go func() {
		done <- runEmbeddedCoreForTest(ctx)
	}()
	err := <-done
	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}

func TestStartWithNoProfileFailsFriendly(t *testing.T) {
	c, err := NewController(t.TempDir(), "test")
	if err != nil {
		t.Fatal(err)
	}
	defer c.logs.Close()
	err = c.Start("")
	if err == nil || !containsText(err.Error(), "还没有配置") {
		t.Fatalf("Start with no profile = %v", err)
	}
	if st := c.GetState(); st.Running || st.Status != statusDisconnected {
		t.Fatalf("state after failed Start = %+v", st)
	}
}

func TestStartStopProxyModeDoesNotKillHost(t *testing.T) {
	c, err := NewController(t.TempDir(), "test")
	if err != nil {
		t.Fatal(err)
	}
	defer c.logs.Close()
	addr, err := pickLocalAddr()
	if err != nil {
		t.Fatal(err)
	}
	var port int
	if _, err := fmtSscanfPort(addr, &port); err != nil {
		t.Fatal(err)
	}
	s := c.GetState().Settings
	s.LocalPort = port
	if _, err := c.UpdateSettings(s); err != nil {
		t.Fatalf("set free port: %v", err)
	}
	in := testProfileInput()
	in.Server = "127.0.0.1:1" // a closed local port: no external network is touched
	p, err := c.AddProfile(in)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Start(p.ID); err != nil {
		t.Fatalf("Start: %v", err)
	}
	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		if st := c.GetState(); st.Running {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if st := c.GetState(); !st.Running {
		t.Fatalf("core did not enter running state: %+v", st)
	}
	time.Sleep(250 * time.Millisecond)
	done := make(chan error, 1)
	go func() { done <- c.Stop() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Stop: %v", err)
		}
	case <-time.After(8 * time.Second):
		t.Fatalf("Stop timed out")
	}
	if st := c.GetState(); st.Running {
		t.Fatalf("state still running after Stop: %+v", st)
	}
}
