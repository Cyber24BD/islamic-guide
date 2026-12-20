package content

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/packs"
	"islamic-guide/internal/kernel/store"
)

// PackInfo describes an installed or available pack for the UI.
type PackInfo struct {
	ID          string `json:"id"`
	Version     string `json:"version"`
	Kind        string `json:"kind"`
	Language    string `json:"language"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Source      string `json:"source"`
	License     string `json:"license"`
	Checksum    string `json:"checksum"`
	SizeBytes   int64  `json:"sizeBytes"`
	RowCount    int    `json:"rowCount"`
	Bundled     bool   `json:"bundled"`
	Installed   bool   `json:"installed"`
	InstalledAt string `json:"installedAt,omitempty"`
}

// Registry manages installed packs and installs bundled/optional archives.
type Registry struct {
	store      *store.Store
	importer   *Importer
	appVersion string
	bus        *events.Bus
	dataDir    string
}

// NewRegistry creates a pack registry. appVersion is checked against manifest.minAppVersion.
func NewRegistry(st *store.Store, appVersion string, bus *events.Bus) *Registry {
	reg := &Registry{store: st, importer: NewImporter(st), appVersion: appVersion, bus: bus, dataDir: st.DataDir()}
	return reg
}

// Importer exposes the pack importer.
func (r *Registry) Importer() *Importer { return r.importer }

// InstallBundled installs or upgrades every bundled pack embedded in the binary.
func (r *Registry) InstallBundled(ctx context.Context) error {
	packsList, err := EmbeddedPacks()
	if err != nil {
		return err
	}
	for _, p := range packsList {
		if !p.Bundled {
			continue
		}
		if _, err := r.InstallArchive(ctx, p.Raw, true); err != nil {
			return fmt.Errorf("install bundled pack %s: %w", p.FileName, err)
		}
	}
	return nil
}

// InstallArchive validates and imports a pack archive and records it as installed.
// When already installed with the same checksum it is a no-op.
func (r *Registry) InstallArchive(ctx context.Context, raw []byte, bundled bool) (PackInfo, error) {
	arch, err := OpenArchive(raw)
	if err != nil {
		return PackInfo{}, err
	}
	m, err := arch.Manifest()
	if err != nil {
		return PackInfo{}, err
	}
	if err := packs.ValidateManifest(m); err != nil {
		return PackInfo{}, err
	}
	if err := packs.CheckMinVersion(m.MinAppVersion, r.appVersion); err != nil {
		return PackInfo{}, err
	}
	sum := arch.SHA256()
	var existingSum string
	err = r.store.DB().QueryRow(`SELECT checksum FROM content_packs WHERE pack_id=?`, m.ID).Scan(&existingSum)
	if err == nil && existingSum == sum {
		return r.infoFromManifest(m, int64(len(raw)), bundled, true, ""), nil
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return PackInfo{}, err
	}
	// If a previous version of this pack is installed, remove its scoped rows first.
	if err == nil {
		var oldKind string
		_ = r.store.DB().QueryRow(`SELECT kind FROM content_packs WHERE pack_id=?`, m.ID).Scan(&oldKind)
		_ = r.removeOldScoped(ctx, m.ID, oldKind)
	}
	if !bundled {
		r.emitInstallProgress(m.ID, 10, false, "")
	}
	res, err := r.importer.Import(ctx, m, func(name string) ([]byte, error) { return arch.Open(m, name) })
	if err != nil {
		if !bundled {
			r.emitInstallProgress(m.ID, 100, true, err.Error())
		}
		return PackInfo{}, err
	}
	if !bundled {
		r.emitInstallProgress(m.ID, 70, false, "")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	b := 0
	if bundled {
		b = 1
	}
	if _, err := r.store.DB().Exec(`INSERT INTO content_packs(pack_id, version, kind, language, title, source, license, checksum, installed_at, size_bytes, enabled, row_count, bundled)
		VALUES(?,?,?,?,?,?,?,?,?,?,1,?,?)
		ON CONFLICT(pack_id) DO UPDATE SET version=excluded.version, kind=excluded.kind, language=excluded.language, title=excluded.title,
			source=excluded.source, license=excluded.license, checksum=excluded.checksum, installed_at=excluded.installed_at, size_bytes=excluded.size_bytes, row_count=excluded.row_count, bundled=excluded.bundled`,
		m.ID, m.Version, m.Kind, m.Language, m.Title, m.Source, m.License, sum, now, len(raw), res.Rows, b); err != nil {
		if !bundled {
			r.emitInstallProgress(m.ID, 100, true, err.Error())
		}
		return PackInfo{}, err
	}
	if !bundled {
		r.emitInstallProgress(m.ID, 88, false, "")
	}
	_ = r.store.RebuildAllFTS()
	if !bundled {
		r.emitInstallProgress(m.ID, 100, true, "")
	}
	if r.bus != nil {
		r.bus.Changed("content", "installed")
	}
	return r.infoFromManifest(m, int64(len(raw)), bundled, true, now), nil
}

// emitInstallProgress reports optional pack import stages so the UI can show
// progress on the pack card and in the progress banner. Message is the pack id.
func (r *Registry) emitInstallProgress(packID string, percent float64, done bool, errText string) {
	if r.bus == nil {
		return
	}
	r.bus.Emit(events.ContentProgress, events.ProgressPayload{
		Operation: "install", Current: int(percent), Total: 100, Percent: percent,
		Message: packID, Done: done, Error: errText,
	})
}

func (r *Registry) removeOldScoped(ctx context.Context, packID, oldKind string) error {
	old, ok := r.findEmbeddedManifest(packID)
	if !ok || old.DataScope == nil {
		_ = oldKind
		return nil
	}
	_, _ = r.importer.RemoveScoped(ctx, old.Kind, old.DataScope)
	return nil
}

// InstallEmbedded installs an optional pack that ships embedded (by pack id).
func (r *Registry) InstallEmbedded(ctx context.Context, packID string) (PackInfo, error) {
	list, err := EmbeddedPacks()
	if err != nil {
		return PackInfo{}, err
	}
	for _, p := range list {
		arch, err := OpenArchive(p.Raw)
		if err != nil {
			continue
		}
		m, err := arch.Manifest()
		if err == nil && m.ID == packID {
			return r.InstallArchive(ctx, p.Raw, p.Bundled)
		}
	}
	return PackInfo{}, fmt.Errorf("pack %q not found in embedded content", packID)
}

// Remove uninstalls an optional pack. Bundled packs cannot be removed.
func (r *Registry) Remove(ctx context.Context, packID string) error {
	var bundled int
	err := r.store.DB().QueryRow(`SELECT bundled FROM content_packs WHERE pack_id=?`, packID).Scan(&bundled)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if bundled == 1 {
		return errors.New("bundled packs cannot be removed")
	}
	m, ok := r.findEmbeddedManifest(packID)
	if !ok || m.DataScope == nil {
		return errors.New("pack cannot be removed (no data scope)")
	}
	if _, err := r.RemoveWithCompact(ctx, packID); err != nil {
		return err
	}
	return nil
}

// RemoveWithCompact uninstalls an optional pack and vacuums the database.
func (r *Registry) RemoveWithCompact(ctx context.Context, packID string) (int64, error) {
	var bundled int
	err := r.store.DB().QueryRow(`SELECT bundled FROM content_packs WHERE pack_id=?`, packID).Scan(&bundled)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if bundled == 1 {
		return 0, errors.New("bundled packs cannot be removed")
	}
	m, ok := r.findEmbeddedManifest(packID)
	if !ok || m.DataScope == nil {
		return 0, errors.New("pack cannot be removed (no data scope)")
	}
	n, err := r.importer.RemoveScoped(ctx, m.Kind, m.DataScope)
	if err != nil {
		return 0, err
	}
	if _, err := r.store.DB().Exec(`DELETE FROM content_packs WHERE pack_id=?`, packID); err != nil {
		return 0, err
	}
	if r.bus != nil {
		r.bus.Changed("content", "removed")
	}
	_ = r.store.RebuildAllFTS()
	if _, _, err := r.Compact(ctx); err != nil {
		return n, err
	}
	return n, nil
}

// List returns installed and available packs, bundled first then optional.
func (r *Registry) List() ([]PackInfo, error) {
	installed, err := r.installedMap()
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []PackInfo
	embedded, _ := EmbeddedPacks()
	for _, p := range embedded {
		arch, err := OpenArchive(p.Raw)
		if err != nil {
			continue
		}
		m, err := arch.Manifest()
		if err != nil {
			continue
		}
		seen[m.ID] = true
		info := r.infoFromManifest(m, int64(len(p.Raw)), p.Bundled, false, "")
		if inst, ok := installed[m.ID]; ok {
			info.Installed = true
			info.Checksum = inst.Checksum
			info.SizeBytes = inst.SizeBytes
			info.RowCount = inst.RowCount
			info.InstalledAt = inst.InstalledAt
			info.Bundled = inst.Bundled
		}
		out = append(out, info)
	}
	for id, inst := range installed {
		if seen[id] {
			continue
		}
		out = append(out, inst)
	}
	return out, nil
}

func (r *Registry) installedMap() (map[string]PackInfo, error) {
	rows, err := r.store.DB().Query(`SELECT pack_id, version, kind, language, title, source, license, checksum, installed_at, size_bytes, row_count, bundled FROM content_packs ORDER BY pack_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]PackInfo{}
	for rows.Next() {
		var p PackInfo
		var b int
		if err := rows.Scan(&p.ID, &p.Version, &p.Kind, &p.Language, &p.Title, &p.Source, &p.License, &p.Checksum, &p.InstalledAt, &p.SizeBytes, &p.RowCount, &b); err != nil {
			return nil, err
		}
		p.Installed = true
		p.Bundled = b == 1
		out[p.ID] = p
	}
	return out, rows.Err()
}

func (r *Registry) infoFromManifest(m packs.Manifest, size int64, bundled, installed bool, installedAt string) PackInfo {
	return PackInfo{
		ID: m.ID, Version: m.Version, Kind: m.Kind, Language: m.Language, Title: m.Title,
		Description: m.Description, Source: m.Source, License: m.License, RowCount: m.RowCount,
		SizeBytes: size, Bundled: bundled, Installed: installed, InstalledAt: installedAt,
	}
}

func (r *Registry) findEmbeddedManifest(packID string) (packs.Manifest, bool) {
	list, err := EmbeddedPacks()
	if err != nil {
		return packs.Manifest{}, false
	}
	for _, p := range list {
		arch, err := OpenArchive(p.Raw)
		if err != nil {
			continue
		}
		m, err := arch.Manifest()
		if err == nil && m.ID == packID {
			return m, true
		}
	}
	return packs.Manifest{}, false
}

// StorageStats summarizes disk usage of packs, DB and attachments.
type StorageStats struct {
	DataDirBytes     int64 `json:"dataDirBytes"`
	DatabaseBytes    int64 `json:"databaseBytes"`
	AttachmentsBytes int64 `json:"attachmentsBytes"`
	BackupsBytes     int64 `json:"backupsBytes"`
	PacksBytes       int64 `json:"packsBytes"`
	InstalledPacks   int   `json:"installedPacks"`
}

// Stats computes current storage usage.
func (r *Registry) Stats() (StorageStats, error) {
	var s StorageStats
	_ = filepath.WalkDir(r.dataDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		s.DataDirBytes += info.Size()
		return nil
	})
	s.DatabaseBytes = fileSize(r.store.Path()) + fileSize(r.store.Path()+"-wal") + fileSize(r.store.Path()+"-shm")
	s.AttachmentsBytes = dirSize(filepath.Join(r.dataDir, "attachments"))
	s.BackupsBytes = dirSize(filepath.Join(r.dataDir, "backups"))
	installed, err := r.installedMap()
	if err == nil {
		s.InstalledPacks = len(installed)
		for _, p := range installed {
			s.PacksBytes += p.SizeBytes
		}
	}
	return s, nil
}

func fileSize(path string) int64 {
	if fi, err := os.Stat(path); err == nil && !fi.IsDir() {
		return fi.Size()
	}
	return 0
}

func dirSize(dir string) int64 {
	var total int64
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if fi, err := d.Info(); err == nil {
			total += fi.Size()
		}
		return nil
	})
	return total
}

// HasPack reports whether a pack id is installed.
func (r *Registry) HasPack(packID string) bool {
	var n int
	_ = r.store.DB().QueryRow(`SELECT COUNT(*) FROM content_packs WHERE pack_id=?`, packID).Scan(&n)
	return n > 0
}

// InstalledPacks returns installed pack ids.
func (r *Registry) InstalledPacks() []string {
	rows, err := r.store.DB().Query(`SELECT pack_id FROM content_packs ORDER BY pack_id`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			out = append(out, strings.TrimSpace(id))
		}
	}
	return out
}
