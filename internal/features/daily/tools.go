package daily

import (
	"context"

	"islamic-guide/internal/kernel/tools"
)

func registerTools(r *tools.Registry, s *Service) {
	r.MustRegister(tools.Tool{
		Name: "daily_get_today", Module: "daily", Kind: tools.KindRead,
		Description: "Get today's deterministic daily ayah and hadith with read/saved state.",
		Schema:      tools.Obj(map[string]any{}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.GetToday()
		},
	})
	r.MustRegister(tools.Tool{
		Name: "daily_get_card", Module: "daily", Kind: tools.KindRead,
		Description: "Get the daily ayah and hadith card for a specific date.",
		Schema: tools.Obj(map[string]any{
			"date": tools.PStr("Gregorian date YYYY-MM-DD"),
		}, "date"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.GetByDate(tools.StringArg(args, "date"))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "daily_get_history", Module: "daily", Kind: tools.KindRead,
		Description: "List daily ayah/hadith read and saved records for a date range.",
		Schema: tools.Obj(map[string]any{
			"from": tools.PStr("Start date YYYY-MM-DD (optional)"),
			"to":   tools.PStr("End date YYYY-MM-DD (optional)"),
		}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.History(tools.StringArg(args, "from"), tools.StringArg(args, "to"))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "daily_mark_read", Module: "daily", Kind: tools.KindWrite,
		Description: "Mark the ayah or hadith of a date as read.",
		Schema: tools.Obj(map[string]any{
			"date": tools.PStr("Gregorian date YYYY-MM-DD (optional, default today)"),
			"kind": tools.PEnum("Which card to mark", "ayah", "hadith"),
		}, "kind"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.MarkRead(tools.StringArg(args, "date"), tools.StringArg(args, "kind"))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "daily_toggle_saved", Module: "daily", Kind: tools.KindWrite,
		Description: "Toggle the saved flag for a date's ayah or hadith.",
		Schema: tools.Obj(map[string]any{
			"date": tools.PStr("Gregorian date YYYY-MM-DD (optional, default today)"),
			"kind": tools.PEnum("Which card to toggle", "ayah", "hadith"),
		}, "kind"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.ToggleSaved(tools.StringArg(args, "date"), tools.StringArg(args, "kind"))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "daily_get_reminder", Module: "daily", Kind: tools.KindRead,
		Description: "Get the daily reminder settings (enabled and HH:MM time).",
		Schema:      tools.Obj(map[string]any{}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.GetReminderSettings(), nil
		},
	})
	r.MustRegister(tools.Tool{
		Name: "daily_set_reminder", Module: "daily", Kind: tools.KindWrite,
		Description: "Set the daily reminder enabled flag and time (HH:MM, 24-hour).",
		Schema: tools.Obj(map[string]any{
			"enabled": tools.PBool("Whether the daily reminder is enabled"),
			"time":    tools.PStr("Local time in HH:MM 24-hour format"),
		}, "enabled", "time"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.SetReminderSettings(ReminderSettings{Enabled: tools.BoolArg(args, "enabled", true), Time: tools.StringArg(args, "time")})
		},
	})
}
