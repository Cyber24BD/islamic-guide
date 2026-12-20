package backup

import (
	"context"

	"islamic-guide/internal/kernel/tools"
)

func registerTools(r *tools.Registry, s *Service) {
	r.MustRegister(tools.Tool{
		Name: "backup_list", Module: "backup", Kind: tools.KindRead,
		Description: "List backup archives in the configured backup folder with date, size and trigger.",
		Schema:      tools.Obj(map[string]any{}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.ListBackups()
		},
	})
	r.MustRegister(tools.Tool{
		Name: "backup_status", Module: "backup", Kind: tools.KindRead,
		Description: "Get backup settings and health: target folder, retention, automatic backup time, last run and backup count.",
		Schema:      tools.Obj(map[string]any{}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.Status()
		},
	})
	r.MustRegister(tools.Tool{
		Name: "backup_now", Module: "backup", Kind: tools.KindWrite,
		Description: "Create a new full backup archive (database, attachments, settings) in the configured backup folder now.",
		Schema:      tools.Obj(map[string]any{}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.CreateBackup(ctx, TriggerManual)
		},
	})
}
