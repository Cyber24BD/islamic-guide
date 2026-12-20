package mcp

import (
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"errors"
	"strings"
	"sync"
	"time"
)

const (
	localTokenRef  = "local_mcp_token"
	localTokenName = "লোকাল MCP ক্লায়েন্ট"
	// defaultRateLimit is the number of /mcp requests allowed per minute per token.
	defaultRateLimit = 240
)

// rateLimiter is a light fixed-window per-token limiter.
type rateLimiter struct {
	mu     sync.Mutex
	limit  int
	window time.Time
	count  int
}

func newRateLimiter(limit int) *rateLimiter {
	if limit <= 0 {
		limit = defaultRateLimit
	}
	return &rateLimiter{limit: limit}
}

func (l *rateLimiter) allow(now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.window.IsZero() || now.Sub(l.window) >= time.Minute {
		l.window = now
		l.count = 0
	}
	if l.count >= l.limit {
		return false
	}
	l.count++
	return true
}

func generateToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// EnsureToken creates the local bearer token when none is stored yet.
func (s *Service) EnsureToken() error {
	s.tokenMu.Lock()
	defer s.tokenMu.Unlock()
	return s.ensureTokenLocked()
}

func (s *Service) ensureTokenLocked() error {
	var id int64
	var enabled int
	err := s.st.DB().QueryRow(`SELECT id, enabled FROM local_tokens ORDER BY id DESC LIMIT 1`).Scan(&id, &enabled)
	if err == nil && enabled == 1 && s.sec.Has(localTokenRef) {
		return nil
	}
	if err != nil && !isNoRows(err) {
		return err
	}
	return s.createTokenLocked()
}

func (s *Service) createTokenLocked() error {
	token, err := generateToken()
	if err != nil {
		return err
	}
	if _, err := s.st.DB().Exec(`DELETE FROM local_tokens`); err != nil {
		return err
	}
	prefix := token
	if len(prefix) > 8 {
		prefix = prefix[:8]
	}
	if _, err := s.st.DB().Exec(`INSERT INTO local_tokens(name, token_ref, prefix, enabled, created_at) VALUES(?,?,?,1,?)`,
		localTokenName, localTokenRef, prefix+"…", nowText(s.now)); err != nil {
		return err
	}
	if err := s.sec.Set(localTokenRef, token); err != nil {
		_, _ = s.st.DB().Exec(`DELETE FROM local_tokens`)
		return err
	}
	return nil
}

// Token returns the current plaintext bearer token, creating one on demand.
// Only the settings UI calls this to reveal the token to the local user.
func (s *Service) Token() (string, error) {
	s.tokenMu.Lock()
	defer s.tokenMu.Unlock()
	if err := s.ensureTokenLocked(); err != nil {
		return "", err
	}
	return s.sec.Get(localTokenRef)
}

// RotateToken generates a new bearer token and invalidates the old one at once.
func (s *Service) RotateToken() (string, error) {
	s.tokenMu.Lock()
	defer s.tokenMu.Unlock()
	if err := s.createTokenLocked(); err != nil {
		return "", err
	}
	s.bus.Changed("mcp", "token-rotated")
	return s.sec.Get(localTokenRef)
}

// TokenInfo returns the metadata of the active token (never the secret).
func (s *Service) TokenInfo() (TokenInfo, error) {
	var t TokenInfo
	var enabled int
	var lastUsed *string
	err := s.st.DB().QueryRow(`SELECT id, name, prefix, enabled, created_at, last_used_at FROM local_tokens ORDER BY id DESC LIMIT 1`).
		Scan(&t.ID, &t.Name, &t.Prefix, &enabled, &t.CreatedAt, &lastUsed)
	if err != nil {
		if isNoRows(err) {
			return t, nil
		}
		return t, err
	}
	t.Enabled = enabled == 1
	if lastUsed != nil {
		t.LastUsedAt = *lastUsed
	}
	return t, nil
}

// verifyAuth checks the Authorization header against the stored token. It
// returns the token row id on success (0 when unauthorized).
func (s *Service) verifyAuth(header string) int64 {
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return 0
	}
	presented := strings.TrimSpace(strings.TrimPrefix(header, prefix))
	if presented == "" || len(presented) > 256 {
		return 0
	}
	s.tokenMu.Lock()
	if err := s.ensureTokenLocked(); err != nil {
		s.tokenMu.Unlock()
		return 0
	}
	expected, err := s.sec.Get(localTokenRef)
	s.tokenMu.Unlock()
	if err != nil || expected == "" {
		return 0
	}
	if subtle.ConstantTimeCompare([]byte(presented), []byte(expected)) != 1 {
		return 0
	}
	var id int64
	var enabled int
	if err := s.st.DB().QueryRow(`SELECT id, enabled FROM local_tokens ORDER BY id DESC LIMIT 1`).Scan(&id, &enabled); err != nil || enabled != 1 {
		return 0
	}
	_, _ = s.st.DB().Exec(`UPDATE local_tokens SET last_used_at=? WHERE id=?`, nowText(s.now), id)
	return id
}

func isNoRows(err error) bool {
	return errors.Is(err, sql.ErrNoRows) || (err != nil && strings.Contains(err.Error(), "no rows"))
}
