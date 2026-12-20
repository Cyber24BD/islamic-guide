package server

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestHealthEndpoint(t *testing.T) {
	s := New(Options{Port: 0, Version: "0.1.0", Name: "Islamic Guide"})
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Stop(context.Background()) }()
	if !s.Running() || s.BaseURL() == "" {
		t.Fatal("server should be running")
	}
	resp, err := http.Get(s.BaseURL() + "/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["status"] != "ok" || body["version"] != "0.1.0" || body["name"] != "Islamic Guide" {
		t.Fatalf("unexpected body: %v", body)
	}
	host, _, _ := net.SplitHostPort(s.Addr())
	if host != "127.0.0.1" {
		t.Fatalf("server must bind loopback only, got %q", host)
	}
}

func TestDisabledServerRefusesToStart(t *testing.T) {
	s := New(Options{Port: 0, Disabled: true})
	if err := s.Start(); !errors.Is(err, ErrDisabled) {
		t.Fatalf("expected ErrDisabled, got %v", err)
	}
	if s.Running() {
		t.Fatal("disabled server must not run")
	}
}

func TestPortConflictSurfaced(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port
	s := New(Options{Port: port})
	if err := s.Start(); err == nil {
		t.Fatal("expected port conflict error")
	}
}

func TestStopIsIdempotent(t *testing.T) {
	s := New(Options{Port: 0})
	_ = s.Start()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := s.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	if s.Running() || s.BaseURL() != "" {
		t.Fatal("server should be stopped")
	}
}

func TestReservedAPIRouteAndPortSetting(t *testing.T) {
	s := New(Options{Port: 0, Version: "0.1.0"})
	s.SetPort(15555)
	if s.Port() != 15555 {
		t.Fatalf("port = %d", s.Port())
	}
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Stop(context.Background()) }()
	s.SetPort(16666) // ignored while running
	if s.Port() != 15555 {
		t.Fatalf("port changed while running: %d", s.Port())
	}
	resp, err := http.Get(s.BaseURL() + "/api/v1/ping")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotImplemented {
		t.Fatalf("/api/v1 status = %d", resp.StatusCode)
	}
	resp2, err := http.Get(s.BaseURL() + "/mcp")
	if err != nil {
		t.Fatal(err)
	}
	resp2.Body.Close()
	if resp2.StatusCode != http.StatusNotFound {
		t.Fatalf("/mcp without handler status = %d", resp2.StatusCode)
	}
}
