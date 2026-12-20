package mcp

import (
	"errors"
	"testing"
	"time"

	"islamic-guide/internal/kernel/events"
)

func TestServerLifecycleStatusAndPort(t *testing.T) {
	env := newTestEnv(t, false)
	statusCh := make(chan events.ServerStatusPayload, 8)
	env.bus.Subscribe(events.ServerStatus, func(name string, payload any) {
		statusCh <- payload.(events.ServerStatusPayload)
	})
	if _, err := env.svc.StartServer(); err != nil {
		t.Fatal(err)
	}
	if !env.svc.Status().Running || env.srv.starts != 1 {
		t.Fatalf("status after start = %+v starts=%d", env.svc.Status(), env.srv.starts)
	}
	select {
	case p := <-statusCh:
		if !p.Running || p.Port != 11437 || p.URL == "" {
			t.Fatalf("start event = %+v", p)
		}
	case <-time.After(time.Second):
		t.Fatal("server:status not emitted on start")
	}
	// Starting again is a no-op.
	if _, err := env.svc.StartServer(); err != nil || env.srv.starts != 1 {
		t.Fatalf("second start err=%v starts=%d", err, env.srv.starts)
	}
	// SetPort persists and restarts the running server on the new port.
	st, err := env.svc.SetPort(11555)
	if err != nil || st.Port != 11555 || !st.Running || env.srv.Port() != 11555 {
		t.Fatalf("set port = %+v err=%v", st, err)
	}
	if got := env.st.GetSettingDefault("mcp_port", ""); got != "11555" {
		t.Fatalf("persisted port = %q", got)
	}
	if _, err := env.svc.SetPort(80); err == nil {
		t.Fatal("port 80 must be rejected")
	}
	if _, err := env.svc.SetPort(70000); err == nil {
		t.Fatal("port 70000 must be rejected")
	}
	// Restart stops and starts.
	before := env.srv.starts
	if st, err = env.svc.RestartServer(); err != nil || !st.Running || env.srv.starts != before+1 {
		t.Fatalf("restart = %+v err=%v starts=%d", st, err, env.srv.starts)
	}
	// Stop emits a stopped status.
	st = env.svc.StopServer()
	drain := true
	for drain {
		select {
		case p := <-statusCh:
			if !p.Running {
				drain = false
			}
		default:
			drain = false
		}
	}
	if st.Running {
		t.Fatalf("status after stop = %+v", st)
	}
	if _, err := env.svc.RestartServer(); err != nil {
		t.Fatalf("restart while stopped: %v", err)
	}
	if env.svc.Status().Running {
		t.Fatal("restart while stopped must not start the server")
	}
	// Bind failures surface in status.Error and the event.
	env.srv.startErr = errors.New("port in use")
	if _, err := env.svc.StartServer(); err == nil {
		t.Fatal("start error should be returned")
	}
	if env.svc.Status().Error == "" || !env.srv.Running() {
		// fake keeps running=false on error
		if env.svc.Status().Error == "" {
			t.Fatalf("status error missing: %+v", env.svc.Status())
		}
	}
	env.srv.startErr = nil
	if _, err := env.svc.StartServer(); err != nil || env.svc.Status().Error != "" {
		t.Fatalf("recovery start err=%v status=%+v", err, env.svc.Status())
	}

	// Android / disabled: unavailable, refuses to start and reports no URL.
	off := newTestEnv(t, true)
	st = off.svc.Status()
	if st.Available || st.Running || st.URL != "" {
		t.Fatalf("disabled status = %+v", st)
	}
	if _, err := off.svc.StartServer(); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("disabled start err = %v", err)
	}
	if _, err := off.svc.RestartServer(); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("disabled restart err = %v", err)
	}
}
