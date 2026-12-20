// Package server is the loopback HTTP server (127.0.0.1 only). It exposes /health
// and, when the MCP engine is attached, /mcp (bearer-protected).
package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"
)

// DefaultPort is the fixed local server port.
const DefaultPort = 11437

// ErrDisabled is returned by Start when the server is disabled on this platform
// or by configuration.
var ErrDisabled = errors.New("local server is disabled")

// Options configures the server.
type Options struct {
	Port     int
	Disabled bool
	Version  string
	Name     string
}

// Server is the loopback HTTP server.
type Server struct {
	opts    Options
	mu      sync.RWMutex
	ln      net.Listener
	httpSrv *http.Server
	mux     *http.ServeMux
	baseURL string
}

// New creates a server (not yet started).
func New(opts Options) *Server {
	if opts.Port == 0 {
		opts.Port = DefaultPort
	}
	if opts.Name == "" {
		opts.Name = "Islamic Guide"
	}
	s := &Server{opts: opts, mux: http.NewServeMux()}
	s.mux.HandleFunc("/health", s.handleHealth)
	s.mux.HandleFunc("/api/v1/", handleReservedAPI)
	return s
}

// handleReservedAPI reserves /api/v1/ for future local API clients.
func handleReservedAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNotImplemented)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": "api v1 is reserved and not implemented yet"})
}

// SetMCPHandler registers the /mcp handler. The handler is responsible for bearer auth.
func (s *Server) SetMCPHandler(h http.Handler) {
	if h == nil {
		return
	}
	s.mux.Handle("/mcp", h)
}

// Mux exposes the underlying mux for tests.
func (s *Server) Mux() *http.ServeMux { return s.mux }

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status":  "ok",
		"version": s.opts.Version,
		"name":    s.opts.Name,
	})
}

// Start binds 127.0.0.1 and serves in the background. Returns an error on port
// conflicts or when disabled.
func (s *Server) Start() error {
	if s.opts.Disabled {
		return ErrDisabled
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ln != nil {
		return errors.New("local server already running")
	}
	addr := fmt.Sprintf("127.0.0.1:%d", s.opts.Port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("local server bind %s: %w", addr, err)
	}
	s.ln = ln
	s.baseURL = "http://" + ln.Addr().String()
	s.httpSrv = &http.Server{
		Handler:           s.securityHeaders(s.mux),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      120 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
	go func(srv *http.Server) {
		_ = srv.Serve(ln)
	}(s.httpSrv)
	return nil
}

func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

// Stop shuts down the server, waiting for in-flight requests up to ctx.
func (s *Server) Stop(ctx context.Context) error {
	s.mu.Lock()
	srv, ln := s.httpSrv, s.ln
	s.httpSrv, s.ln, s.baseURL = nil, nil, ""
	s.mu.Unlock()
	if srv == nil {
		return nil
	}
	err := srv.Shutdown(ctx)
	if ln != nil {
		_ = ln.Close()
	}
	if errors.Is(err, context.DeadlineExceeded) {
		_ = srv.Close()
	}
	return err
}

// Running reports whether the listener is active.
func (s *Server) Running() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.ln != nil
}

// BaseURL returns the bound URL (empty when stopped).
func (s *Server) BaseURL() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.baseURL
}

// Port returns the configured port.
func (s *Server) Port() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.opts.Port
}

// Disabled reports whether the server was configured disabled (Android/config).
func (s *Server) Disabled() bool { return s.opts.Disabled }

// SetPort changes the configured port. It is ignored while the server is running.
func (s *Server) SetPort(port int) {
	if port <= 0 {
		port = DefaultPort
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ln == nil {
		s.opts.Port = port
	}
}

// Addr returns the bound address (empty when stopped).
func (s *Server) Addr() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.ln == nil {
		return ""
	}
	return s.ln.Addr().String()
}
