package content

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"islamic-guide/internal/kernel/events"
)

// Downloader fetches optional pack archives over HTTPS into a staging folder
// under the data directory (never the OS temp dir), verifying size and checksum.
type Downloader struct {
	DataDir string
	Bus     *events.Bus
	Client  *http.Client
	MaxSize int64
}

// NewDownloader creates a downloader with conservative defaults.
func NewDownloader(dataDir string, bus *events.Bus) *Downloader {
	return &Downloader{
		DataDir: dataDir,
		Bus:     bus,
		Client:  &http.Client{Timeout: 10 * time.Minute},
		MaxSize: 64 << 20,
	}
}

// ErrChecksumMismatch is returned when a downloaded archive does not match its expected SHA-256.
var ErrChecksumMismatch = errors.New("download: checksum mismatch")

// Fetch downloads rawURL (HTTPS only), verifies its SHA-256 and size cap, and stages
// the archive under <dataDir>/content/<sha256>.zip. It returns the archive bytes.
func (d *Downloader) Fetch(ctx context.Context, rawURL, wantSHA string) ([]byte, error) {
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return nil, errors.New("download: only https URLs are allowed")
	}
	wantSHA = strings.ToLower(strings.TrimSpace(wantSHA))
	if len(wantSHA) != 64 {
		return nil, errors.New("download: sha256 is required")
	}
	maxSize := d.MaxSize
	if maxSize <= 0 {
		maxSize = 64 << 20
	}
	client := d.Client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Minute}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "IslamicGuide/"+appUserAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download: server returned %s", resp.Status)
	}
	if resp.ContentLength > maxSize {
		return nil, errors.New("download: file exceeds size limit")
	}
	d.emit("download", 0, resp.ContentLength, "start", false)
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxSize+1))
	if err != nil {
		return nil, fmt.Errorf("download: %w", err)
	}
	if int64(len(body)) > maxSize {
		return nil, errors.New("download: file exceeds size limit")
	}
	sum := sha256.Sum256(body)
	got := hex.EncodeToString(sum[:])
	if got != wantSHA {
		return nil, ErrChecksumMismatch
	}
	dir := filepath.Join(d.DataDir, "content")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	finalPath := filepath.Join(dir, got+".zip")
	tmpPath := finalPath + ".part"
	if err := os.WriteFile(tmpPath, body, 0o600); err != nil {
		return nil, err
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		_ = os.Remove(tmpPath)
		return nil, err
	}
	d.emit("download", int64(len(body)), int64(len(body)), "done", true)
	return body, nil
}

func (d *Downloader) emit(op string, cur, total int64, msg string, done bool) {
	if d.Bus == nil {
		return
	}
	pct := 100.0
	if total > 0 && !done {
		pct = float64(cur) * 100 / float64(total)
	}
	d.Bus.Emit(events.ContentProgress, events.ProgressPayload{Operation: op, Current: int(cur), Total: int(total), Percent: pct, Message: msg, Done: done})
}

const appUserAgent = "0.1"
