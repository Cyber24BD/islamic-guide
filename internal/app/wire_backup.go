package app

import (
	"context"

	"islamic-guide/internal/features/backup"
)

// wireBackup creates the backup service and registers its module (tools and
// the scheduled automatic backup job).
func (rt *Runtime) wireBackup() error {
	rt.Backup = backup.NewService(backup.Deps{
		Paths: backup.Paths{
			DataDir:           rt.Paths.DataDir,
			DBPath:            rt.Paths.DBPath,
			AttachDir:         rt.Paths.Attach,
			DefaultBackupsDir: rt.Paths.Backups,
		},
		Store:      rt.Store,
		Bus:        rt.Bus,
		Packs:      backupPacks{rt: rt},
		Host:       &backupHost{rt: rt},
		AppVersion: Version,
		Migrations: rt.Modules.Migrations(),
		Now:        rt.Now,
	})
	m := backup.NewModule(rt.Backup)
	m.SetScheduler(rt.Scheduler)
	return rt.Modules.Register(m)
}

// backupHost pauses jobs/streams and closes the database around the file swap.
type backupHost struct {
	rt          *Runtime
	schedPaused bool
}

func (h *backupHost) BeforeRestore(ctx context.Context) error {
	if h.rt.Scheduler.Running() {
		h.schedPaused = true
	}
	h.rt.Scheduler.Stop()
	if h.rt.AI != nil {
		if err := h.rt.AI.CancelAllAndWait(ctx); err != nil {
			h.resumeScheduler()
			return err
		}
	}
	if err := h.rt.Store.Close(); err != nil {
		h.resumeScheduler()
		return err
	}
	return nil
}

func (h *backupHost) AfterRestore(ctx context.Context) error {
	if err := h.rt.Store.Reopen(); err != nil {
		return err
	}
	if _, err := h.rt.Store.Migrate(h.rt.Modules.Migrations()); err != nil {
		return err
	}
	return h.rt.Store.RebuildAllFTS()
}

func (h *backupHost) Resume(ctx context.Context) error {
	h.resumeScheduler()
	return nil
}

func (h *backupHost) resumeScheduler() {
	if h.schedPaused {
		h.rt.Scheduler.Start(context.Background())
		h.schedPaused = false
	}
}

type backupPacks struct{ rt *Runtime }

func (p backupPacks) InstalledPacks(ctx context.Context) ([]backup.ManifestPack, error) {
	infos, err := p.rt.Content.List()
	if err != nil {
		return nil, err
	}
	out := make([]backup.ManifestPack, 0, len(infos))
	for _, info := range infos {
		if !info.Installed {
			continue
		}
		out = append(out, backup.ManifestPack{ID: info.ID, Version: info.Version, Checksum: info.Checksum})
	}
	return out, nil
}

func (p backupPacks) EnsureBundled(ctx context.Context) error {
	return p.rt.Content.InstallBundled(ctx)
}
