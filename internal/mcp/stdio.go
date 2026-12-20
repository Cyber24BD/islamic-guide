package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	stdioStderrLimit = 4096
	stdioMaxLine     = 4 << 20
)

var (
	errClosed         = errors.New("mcp: client is closed")
	errProcessExited  = errors.New("mcp: server process exited")
	errTooManyRestart = errors.New("mcp: server process crashed repeatedly")
)

type callResult struct {
	resp clientResponse
	err  error
}

// stdioClient spawns a local MCP server process on demand and speaks
// newline-delimited JSON-RPC over stdin/stdout. A crashed process is restarted
// once on the next call; stderr is kept in a small ring buffer for diagnostics.
type stdioClient struct {
	cfg       ExternalServer
	version   string
	clientID  string
	hsMu      sync.Mutex
	writeMu   sync.Mutex
	mu        sync.Mutex
	cmd       *exec.Cmd
	stdin     io.WriteCloser
	alive     bool
	started   bool
	restarts  int
	closed    bool
	nextID    int64
	pending   map[int64]chan callResult
	stderrMu  sync.Mutex
	stderrBuf []byte
}

func newStdioClient(cfg ExternalServer, version, clientID string) *stdioClient {
	return &stdioClient{cfg: cfg, version: version, clientID: clientID, pending: map[int64]chan callResult{}}
}

func (c *stdioClient) env() []string {
	env := os.Environ()
	keys := make([]string, 0, len(c.cfg.Env))
	for k := range c.cfg.Env {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		env = append(env, k+"="+c.cfg.Env[k])
	}
	return env
}

// startLocked spawns the process. Caller must hold c.mu.
func (c *stdioClient) startLocked() error {
	cmd := exec.Command(c.cfg.Command, c.cfg.Args...)
	cmd.Env = c.env()
	if strings.TrimSpace(c.cfg.Cwd) != "" {
		cmd.Dir = c.cfg.Cwd
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	c.cmd = cmd
	c.stdin = stdin
	c.alive = true
	go c.readStdout(stdout, cmd)
	go c.readStderr(stderr)
	go c.wait(cmd)
	return nil
}

func (c *stdioClient) readStdout(r io.Reader, cmd *exec.Cmd) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), stdioMaxLine)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var msg clientResponse
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			continue
		}
		id, ok := parseRawID(msg.ID)
		if !ok {
			continue
		}
		c.mu.Lock()
		if c.cmd != cmd {
			c.mu.Unlock()
			continue
		}
		ch := c.pending[id]
		delete(c.pending, id)
		c.mu.Unlock()
		if ch != nil {
			ch <- callResult{resp: msg}
		}
	}
}

func (c *stdioClient) readStderr(r io.Reader) {
	buf := make([]byte, 1024)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			c.stderrMu.Lock()
			c.stderrBuf = append(c.stderrBuf, buf[:n]...)
			if len(c.stderrBuf) > stdioStderrLimit {
				c.stderrBuf = c.stderrBuf[len(c.stderrBuf)-stdioStderrLimit:]
			}
			c.stderrMu.Unlock()
		}
		if err != nil {
			return
		}
	}
}

func (c *stdioClient) stderrTail() string {
	c.stderrMu.Lock()
	defer c.stderrMu.Unlock()
	return strings.TrimSpace(string(c.stderrBuf))
}

func (c *stdioClient) wait(cmd *exec.Cmd) {
	waitErr := cmd.Wait()
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cmd != cmd {
		return
	}
	c.alive = false
	c.stdin = nil
	msg := "mcp: server process exited"
	if waitErr != nil {
		msg += ": " + waitErr.Error()
	}
	if tail := c.stderrTail(); tail != "" {
		if len(tail) > 300 {
			tail = tail[len(tail)-300:]
		}
		msg += " — " + tail
	}
	for id, ch := range c.pending {
		delete(c.pending, id)
		ch <- callResult{err: fmt.Errorf("%w: %s", errProcessExited, msg)}
	}
}

// ensureReady starts the process if needed and performs the MCP handshake.
func (c *stdioClient) ensureReady(ctx context.Context) error {
	c.hsMu.Lock()
	defer c.hsMu.Unlock()
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return errClosed
	}
	if c.alive {
		c.mu.Unlock()
		return nil
	}
	if c.started {
		if c.restarts >= 1 {
			c.mu.Unlock()
			return errTooManyRestart
		}
		c.restarts++
	}
	c.started = true
	if err := c.startLocked(); err != nil {
		c.cmd = nil
		c.alive = false
		c.mu.Unlock()
		return fmt.Errorf("spawn %s: %w", c.cfg.Command, err)
	}
	c.mu.Unlock()

	hctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	if _, err := c.requestRaw(hctx, "initialize", map[string]any{
		"protocolVersion": ProtocolVersion,
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": c.clientID, "version": c.version},
	}); err != nil {
		c.kill()
		return fmt.Errorf("initialize: %w", err)
	}
	if err := c.notifyRaw(hctx, "notifications/initialized", map[string]any{}); err != nil {
		c.kill()
		return fmt.Errorf("initialized notification: %w", err)
	}
	return nil
}

func (c *stdioClient) kill() {
	c.mu.Lock()
	cmd := c.cmd
	c.mu.Unlock()
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
}

func (c *stdioClient) writeLine(ctx context.Context, data []byte) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	c.mu.Lock()
	stdin := c.stdin
	alive := c.alive
	c.mu.Unlock()
	if !alive || stdin == nil {
		return errProcessExited
	}
	_, err := stdin.Write(data)
	return err
}

func (c *stdioClient) requestRaw(ctx context.Context, method string, params any) (json.RawMessage, error) {
	c.mu.Lock()
	if !c.alive {
		c.mu.Unlock()
		return nil, errProcessExited
	}
	c.nextID++
	id := c.nextID
	ch := make(chan callResult, 1)
	c.pending[id] = ch
	c.mu.Unlock()

	payload, err := json.Marshal(rpcRequest{JSONRPC: "2.0", ID: json.RawMessage(strconv.FormatInt(id, 10)), Method: method, Params: mustJSON(params)})
	if err != nil {
		c.dropPending(id)
		return nil, err
	}
	if err := c.writeLine(ctx, append(payload, '\n')); err != nil {
		c.dropPending(id)
		return nil, fmt.Errorf("%w: %v", errProcessExited, err)
	}
	select {
	case res := <-ch:
		if res.err != nil {
			return nil, res.err
		}
		if res.resp.Error != nil {
			return nil, res.resp.Error
		}
		return res.resp.Result, nil
	case <-ctx.Done():
		c.dropPending(id)
		return nil, fmt.Errorf("%s: %w", method, ctx.Err())
	}
}

func (c *stdioClient) dropPending(id int64) {
	c.mu.Lock()
	delete(c.pending, id)
	c.mu.Unlock()
}

func (c *stdioClient) notifyRaw(ctx context.Context, method string, params any) error {
	msg := map[string]any{"jsonrpc": "2.0", "method": method}
	if params != nil {
		msg["params"] = params
	}
	payload, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	return c.writeLine(ctx, append(payload, '\n'))
}

func (c *stdioClient) Call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	if err := c.ensureReady(ctx); err != nil {
		return nil, err
	}
	res, err := c.requestRaw(ctx, method, params)
	if errors.Is(err, errProcessExited) && ctx.Err() == nil {
		// The process crashed mid-call; restart once and retry.
		if rerr := c.ensureReady(ctx); rerr != nil {
			return nil, rerr
		}
		return c.requestRaw(ctx, method, params)
	}
	return res, err
}

func (c *stdioClient) Notify(ctx context.Context, method string, params any) error {
	if err := c.ensureReady(ctx); err != nil {
		return err
	}
	// Avoid recursion: ensureReady already handshakes, so a notification
	// arriving here is always for the current process.
	return c.notifyRaw(ctx, method, params)
}

func (c *stdioClient) Close() error {
	c.hsMu.Lock()
	defer c.hsMu.Unlock()
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	cmd := c.cmd
	stdin := c.stdin
	c.mu.Unlock()
	if stdin != nil {
		_ = stdin.Close()
	}
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
	return nil
}
