package mcp

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/secrets"
	"islamic-guide/internal/kernel/store"
	"islamic-guide/internal/kernel/tools"
)

// DefaultPort is the loopback port used when mcp_port is unset.
const DefaultPort = 11437

// AuditRunner is the guard subset the MCP server uses for write/delete calls.
type AuditRunner interface {
	Run(ctx context.Context, actor string, sessionID int64, toolName string, args map[string]any) (tools.Envelope, int64)
}

// LocalServer is the loopback HTTP server subset managed by the MCP service.
type LocalServer interface {
	Running() bool
	BaseURL() string
	Addr() string
	Port() int
	SetPort(port int)
	Start() error
	Stop(ctx context.Context) error
}

// Deps configures the MCP service.
type Deps struct {
	Store    *store.Store
	Secrets  *secrets.Manager
	Bus      *events.Bus
	Tools    *tools.Registry
	Audit    AuditRunner
	Server   LocalServer
	Version  string
	Name     string
	Now      func() time.Time
	Disabled bool
}

// Service owns the local MCP server state, bearer tokens, external MCP
// servers and the dynamic tools registered for the AI assistant.
type Service struct {
	st       *store.Store
	sec      *secrets.Manager
	bus      *events.Bus
	reg      *tools.Registry
	audit    AuditRunner
	srv      LocalServer
	version  string
	name     string
	now      func() time.Time
	disabled bool

	tokenMu sync.Mutex
	limiter *rateLimiter

	mu         sync.Mutex
	lastErr    string
	registered map[int64][]string
	stdio      map[int64]*stdioClient
	nowFn      func() time.Time
}

// NewService creates the MCP service.
func NewService(d Deps) *Service {
	now := d.Now
	if now == nil {
		now = time.Now
	}
	name := d.Name
	if name == "" {
		name = "Islamic Guide"
	}
	return &Service{
		st: d.Store, sec: d.Secrets, bus: d.Bus, reg: d.Tools, audit: d.Audit, srv: d.Server,
		version: d.Version, name: name, now: now, disabled: d.Disabled,
		limiter:    newRateLimiter(defaultRateLimit),
		registered: map[int64][]string{},
		stdio:      map[int64]*stdioClient{},
	}
}

// SetClock overrides the clock for tests.
func (s *Service) SetClock(fn func() time.Time) {
	if fn != nil {
		s.now = fn
	}
}

// SetRateLimit overrides the per-minute request limit (tests).
func (s *Service) SetRateLimit(n int) {
	s.limiter = newRateLimiter(n)
}

// Available reports whether the local server can run on this platform/config.
func (s *Service) Available() bool {
	return !s.disabled && s.srv != nil
}

func (s *Service) settingPort() (int, bool) {
	v, ok, err := s.st.GetSetting("mcp_port")
	if err != nil || !ok {
		return 0, false
	}
	p, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || p < 1024 || p > 65535 {
		return 0, false
	}
	return p, true
}

func (s *Service) readOnly() bool {
	return s.st.GetSettingDefault("mcp_read_only", "0") == "1"
}

func (s *Service) effectivePort() int {
	if p, ok := s.settingPort(); ok {
		return p
	}
	if s.srv != nil {
		return s.srv.Port()
	}
	return DefaultPort
}

// Status returns the current local server state.
func (s *Service) Status() ServerStatus {
	st := ServerStatus{
		Available:  s.Available(),
		Port:       s.effectivePort(),
		ReadOnly:   s.readOnly(),
		ClientName: s.name,
	}
	if s.srv != nil {
		st.Running = s.srv.Running()
		st.URL = s.srv.BaseURL()
	}
	if !s.Available() {
		st.Running = false
		st.URL = ""
	}
	s.mu.Lock()
	st.Error = s.lastErr
	s.mu.Unlock()
	if ti, err := s.TokenInfo(); err == nil && ti.ID != 0 {
		st.HasToken = true
		st.TokenPrefix = ti.Prefix
	}
	return st
}

func (s *Service) emitStatus(errMsg string) {
	if s.bus == nil {
		return
	}
	st := s.Status()
	s.bus.Emit(events.ServerStatus, events.ServerStatusPayload{
		Running: st.Running, Port: st.Port, URL: st.URL, Error: errMsg,
	})
}

// StartServer binds the loopback server. It is a no-op when already running.
func (s *Service) StartServer() (ServerStatus, error) {
	if !s.Available() {
		return s.Status(), ErrUnavailable
	}
	if s.srv.Running() {
		return s.Status(), nil
	}
	if p, ok := s.settingPort(); ok && s.srv.Port() != p {
		s.srv.SetPort(p)
	}
	if err := s.EnsureToken(); err != nil {
		s.mu.Lock()
		s.lastErr = err.Error()
		s.mu.Unlock()
		s.emitStatus(err.Error())
		return s.Status(), err
	}
	err := s.srv.Start()
	msg := ""
	if err != nil {
		msg = "পোর্ট ব্যবহার করা যাচ্ছে না: " + err.Error()
	}
	s.mu.Lock()
	s.lastErr = msg
	s.mu.Unlock()
	s.emitStatus(msg)
	return s.Status(), err
}

// StopServer shuts the loopback server down.
func (s *Service) StopServer() ServerStatus {
	if s.srv == nil {
		return s.Status()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := s.srv.Stop(ctx); err != nil {
		s.mu.Lock()
		s.lastErr = err.Error()
		s.mu.Unlock()
	}
	s.emitStatus("")
	return s.Status()
}

// RestartServer restarts the loopback server (used after port/token changes).
func (s *Service) RestartServer() (ServerStatus, error) {
	if !s.Available() {
		return s.Status(), ErrUnavailable
	}
	wasRunning := s.srv.Running()
	if wasRunning {
		s.StopServer()
	}
	if !wasRunning {
		// Nothing to restart, but keep status fresh.
		s.emitStatus("")
		return s.Status(), nil
	}
	return s.StartServer()
}

// SetPort persists mcp_port and restarts a running server on the new port.
func (s *Service) SetPort(port int) (ServerStatus, error) {
	if port < 1024 || port > 65535 {
		return s.Status(), errors.New("mcp: port must be between 1024 and 65535")
	}
	if err := s.st.SetSetting("mcp_port", strconv.Itoa(port)); err != nil {
		return s.Status(), err
	}
	if s.srv == nil {
		return s.Status(), nil
	}
	wasRunning := s.srv.Running()
	if wasRunning {
		s.StopServer()
	}
	s.srv.SetPort(port)
	if !wasRunning {
		s.emitStatus("")
		return s.Status(), nil
	}
	return s.StartServer()
}

// SetReadOnly toggles read-only mode (writes/deletes blocked for MCP clients).
func (s *Service) SetReadOnly(enabled bool) (ServerStatus, error) {
	if err := s.st.SetSetting("mcp_read_only", intToString(intBool(enabled))); err != nil {
		return s.Status(), err
	}
	if s.bus != nil {
		s.bus.Changed("mcp", "settings")
	}
	return s.Status(), nil
}

func intToString(n int) string { return strconv.Itoa(n) }

// Close stops external stdio clients. The local server is stopped by the runtime.
func (s *Service) Close(ctx context.Context) error {
	s.mu.Lock()
	clients := make([]*stdioClient, 0, len(s.stdio))
	for _, c := range s.stdio {
		clients = append(clients, c)
	}
	s.stdio = map[int64]*stdioClient{}
	s.mu.Unlock()
	var errs []error
	for _, c := range clients {
		if err := c.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
