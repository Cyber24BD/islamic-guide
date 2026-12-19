package chat

import (
	"crypto/rand"
	"encoding/hex"
	"sync"

	"islamic-guide/internal/kernel/events"
)

// ApprovalManager tracks pending approval requests for write/delete tools.
type ApprovalManager struct {
	mu      sync.Mutex
	pending map[string]*pendingApproval
	seq     int
}

type pendingApproval struct {
	payload events.AIApprovalPayload
	ch      chan bool
}

// NewApprovalManager creates an empty approval manager.
func NewApprovalManager() *ApprovalManager {
	return &ApprovalManager{pending: map[string]*pendingApproval{}}
}

func newRequestID(seq int) string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err == nil {
		return "apr_" + hex.EncodeToString(b[:])
	}
	return "apr_" + itoa(seq)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// Request registers a pending approval and returns its id and decision channel.
// Resolve or CancelSession sends exactly one decision on the channel.
func (a *ApprovalManager) Request(payload events.AIApprovalPayload) (string, <-chan bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.seq++
	if payload.ID == "" {
		payload.ID = newRequestID(a.seq)
	}
	ch := make(chan bool, 1)
	a.pending[payload.ID] = &pendingApproval{payload: payload, ch: ch}
	return payload.ID, ch
}

// Resolve delivers a decision to a pending approval. It returns false when the
// request id is unknown or already resolved.
func (a *ApprovalManager) Resolve(id string, approved bool) bool {
	a.mu.Lock()
	p, ok := a.pending[id]
	if ok {
		delete(a.pending, id)
	}
	a.mu.Unlock()
	if !ok {
		return false
	}
	p.ch <- approved
	return true
}

// CancelSession rejects every pending approval belonging to a session (or all
// sessions when sessionID is 0).
func (a *ApprovalManager) CancelSession(sessionID int64) {
	a.mu.Lock()
	targets := make([]*pendingApproval, 0)
	for id, p := range a.pending {
		if sessionID == 0 || p.payload.SessionID == sessionID {
			targets = append(targets, p)
			delete(a.pending, id)
		}
	}
	a.mu.Unlock()
	for _, p := range targets {
		p.ch <- false
	}
}

// Forget drops a pending approval without sending a decision (used when the
// waiting run was cancelled before any decision).
func (a *ApprovalManager) Forget(id string) {
	a.mu.Lock()
	delete(a.pending, id)
	a.mu.Unlock()
}

// Pending lists pending approvals, optionally filtered by session.
func (a *ApprovalManager) Pending(sessionID int64) []events.AIApprovalPayload {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]events.AIApprovalPayload, 0, len(a.pending))
	for _, p := range a.pending {
		if sessionID == 0 || p.payload.SessionID == sessionID {
			out = append(out, p.payload)
		}
	}
	return out
}

// Count returns the number of pending approvals.
func (a *ApprovalManager) Count() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.pending)
}
