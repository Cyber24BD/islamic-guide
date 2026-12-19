package worship

import (
	"context"

	"islamic-guide/internal/kernel/tools"
)

func strOr(args map[string]any, key, fallback string) string {
	if v := tools.StringArg(args, key); v != "" {
		return v
	}
	return fallback
}

func registerTools(r *tools.Registry, s *Service) {
	r.MustRegister(tools.Tool{
		Name: "worship_get_day", Module: "worship", Kind: tools.KindRead,
		Description: "Get the daily ibadah checklist (five farz, sunnah, witr, tilawat, zikr, fasting) with statuses for a date.",
		Schema: tools.Obj(map[string]any{
			"date": tools.PStr("Gregorian date YYYY-MM-DD (optional, default today)"),
		}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.GetDay(tools.StringArg(args, "date"))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "worship_list_items", Module: "worship", Kind: tools.KindRead,
		Description: "List all worship checklist item definitions with their ids and kinds.",
		Schema:      tools.Obj(map[string]any{}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.ListItems()
		},
	})
	r.MustRegister(tools.Tool{
		Name: "worship_summary", Module: "worship", Kind: tools.KindRead,
		Description: "Get the daily worship summary: checklist progress, qaza remaining and habit progress.",
		Schema: tools.Obj(map[string]any{
			"date": tools.PStr("Gregorian date YYYY-MM-DD (optional, default today)"),
		}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.Summary(tools.StringArg(args, "date"))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "worship_qaza_summary", Module: "worship", Kind: tools.KindRead,
		Description: "Get remaining and made-up qaza prayer counts per prayer and kind.",
		Schema:      tools.Obj(map[string]any{}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.GetQazaSummary()
		},
	})
	r.MustRegister(tools.Tool{
		Name: "worship_list_habits", Module: "worship", Kind: tools.KindRead,
		Description: "List active habits (optionally including archived ones).",
		Schema: tools.Obj(map[string]any{
			"includeArchived": tools.PBool("Include archived habits"),
		}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.ListHabits(tools.BoolArg(args, "includeArchived", false))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "worship_get_habit", Module: "worship", Kind: tools.KindRead,
		Description: "Get one habit definition by id.",
		Schema: tools.Obj(map[string]any{
			"id": tools.PInt("Habit id", tools.Num(1), nil),
		}, "id"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.GetHabit(tools.IntArg(args, "id", 0))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "worship_get_qaza", Module: "worship", Kind: tools.KindRead,
		Description: "Get one qaza ledger entry by id.",
		Schema: tools.Obj(map[string]any{
			"id": tools.PInt("Qaza entry id", tools.Num(1), nil),
		}, "id"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.getQaza(tools.IntArg(args, "id", 0))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "worship_habit_history", Module: "worship", Kind: tools.KindRead,
		Description: "Get a habit's log history, current streak and best streak for a date range.",
		Schema: tools.Obj(map[string]any{
			"habitId": tools.PInt("Habit id", tools.Num(1), nil),
			"from":    tools.PStr("Start date YYYY-MM-DD (optional)"),
			"to":      tools.PStr("End date YYYY-MM-DD (optional)"),
		}, "habitId"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.HabitHistory(tools.IntArg(args, "habitId", 0), tools.StringArg(args, "from"), tools.StringArg(args, "to"))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "worship_mark_prayer", Module: "worship", Kind: tools.KindWrite,
		Description: "Mark a worship checklist item as done, missed or clear for a date.",
		Schema: tools.Obj(map[string]any{
			"date":   tools.PStr("Gregorian date YYYY-MM-DD (optional, default today)"),
			"itemId": tools.PInt("Checklist item id from worship_list_items", tools.Num(1), nil),
			"status": tools.PEnum("Status to set", "done", "missed", "clear"),
		}, "itemId", "status"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.MarkItem(tools.StringArg(args, "date"), tools.IntArg(args, "itemId", 0), tools.StringArg(args, "status"))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "worship_set_qaza", Module: "worship", Kind: tools.KindWrite,
		Description: "Add a qaza entry, or update an existing entry when id is provided.",
		Schema: tools.Obj(map[string]any{
			"id":     tools.PInt("Existing qaza entry id (optional; omit to add)", tools.Num(1), nil),
			"prayer": tools.PEnum("Prayer", "fajr", "dhuhr", "asr", "maghrib", "isha"),
			"kind":   tools.PEnum("Kind", "farz", "sunnah", "witr"),
			"count":  tools.PInt("Count (1-100000)", tools.Num(1), tools.Num(100000)),
			"note":   tools.PStr("Optional note (reason etc.)"),
		}, "count"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			count := int(tools.IntArg(args, "count", 0))
			if id := tools.IntArg(args, "id", 0); id > 0 {
				return s.UpdateQaza(id, count, tools.StringArg(args, "note"))
			}
			return s.AddQaza(tools.StringArg(args, "prayer"), strOr(args, "kind", "farz"), count, tools.StringArg(args, "note"))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "worship_makeup_qaza", Module: "worship", Kind: tools.KindWrite,
		Description: "Record qaza prayers that were made up, reducing the remaining count.",
		Schema: tools.Obj(map[string]any{
			"date":   tools.PStr("Date YYYY-MM-DD (optional, default today)"),
			"prayer": tools.PEnum("Prayer", "fajr", "dhuhr", "asr", "maghrib", "isha"),
			"kind":   tools.PEnum("Kind", "farz", "sunnah", "witr"),
			"count":  tools.PInt("Count (1-100000)", tools.Num(1), tools.Num(100000)),
		}, "prayer", "count"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.MarkQazaMadeUp(tools.StringArg(args, "date"), tools.StringArg(args, "prayer"), strOr(args, "kind", "farz"), int(tools.IntArg(args, "count", 0)))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "worship_add_habit", Module: "worship", Kind: tools.KindWrite,
		Description: "Create a new habit to track daily.",
		Schema: tools.Obj(map[string]any{
			"name":        tools.PStrRange("Habit name in Bangla", 1, 80),
			"icon":        tools.PStr("Optional icon name"),
			"targetType":  tools.PEnum("Target type", "check", "count"),
			"targetValue": tools.PInt("Daily target value (1-10000)", tools.Num(1), tools.Num(10000)),
		}, "name"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.AddHabit(tools.StringArg(args, "name"), tools.StringArg(args, "icon"),
				strOr(args, "targetType", "check"), int(tools.IntArg(args, "targetValue", 1)))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "worship_log_habit", Module: "worship", Kind: tools.KindWrite,
		Description: "Set a habit's value for a date (0 clears the log).",
		Schema: tools.Obj(map[string]any{
			"habitId": tools.PInt("Habit id", tools.Num(1), nil),
			"date":    tools.PStr("Date YYYY-MM-DD (optional, default today)"),
			"value":   tools.PInt("Value (0-10000)", tools.Num(0), tools.Num(10000)),
		}, "habitId", "value"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.LogHabit(tools.IntArg(args, "habitId", 0), tools.StringArg(args, "date"), int(tools.IntArg(args, "value", 0)))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "worship_delete_habit", Module: "worship", Kind: tools.KindDelete,
		Description: "Permanently delete a habit and its logs. Always requires user approval.",
		Schema: tools.Obj(map[string]any{
			"id": tools.PInt("Habit id", tools.Num(1), nil),
		}, "id"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			id := tools.IntArg(args, "id", 0)
			if err := s.DeleteHabit(id); err != nil {
				return nil, err
			}
			return map[string]any{"deleted": id}, nil
		},
	})
	r.MustRegister(tools.Tool{
		Name: "worship_delete_qaza", Module: "worship", Kind: tools.KindDelete,
		Description: "Delete a qaza ledger entry by id. Always requires user approval.",
		Schema: tools.Obj(map[string]any{
			"id": tools.PInt("Qaza entry id", tools.Num(1), nil),
		}, "id"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			id := tools.IntArg(args, "id", 0)
			if err := s.DeleteQaza(id); err != nil {
				return nil, err
			}
			return map[string]any{"deleted": id}, nil
		},
	})
}
