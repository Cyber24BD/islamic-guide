package tasbih

import (
	"context"

	"islamic-guide/internal/kernel/tools"
)

func registerTools(r *tools.Registry, s *Service) {
	r.MustRegister(tools.Tool{
		Name: "tasbih_list_presets", Module: "tasbih", Kind: tools.KindRead,
		Description: "List all tasbih dhikr presets with default repeat targets.",
		Schema:      tools.Obj(map[string]any{}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.ListPresets()
		},
	})
	r.MustRegister(tools.Tool{
		Name: "tasbih_get_preset", Module: "tasbih", Kind: tools.KindRead,
		Description: "Get one tasbih preset by id.",
		Schema: tools.Obj(map[string]any{
			"id": tools.PInt("Preset id", tools.Num(1), nil),
		}, "id"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.getPreset(tools.IntArg(args, "id", 0))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "tasbih_get_session", Module: "tasbih", Kind: tools.KindRead,
		Description: "Get a tasbih session by id, or the active session when id is omitted or 0.",
		Schema: tools.Obj(map[string]any{
			"id": tools.PInt("Session id (optional; 0 = active session)", tools.Num(0), nil),
		}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			id := tools.IntArg(args, "id", 0)
			if id > 0 {
				return s.GetSession(id)
			}
			active, err := s.ActiveSession()
			if err != nil {
				return nil, err
			}
			if active == nil {
				return map[string]any{"active": nil}, nil
			}
			return active, nil
		},
	})
	r.MustRegister(tools.Tool{
		Name: "tasbih_summary", Module: "tasbih", Kind: tools.KindRead,
		Description: "Get tasbih totals: all-time count, today's count, sessions and breakdown by dhikr.",
		Schema:      tools.Obj(map[string]any{}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.Summary()
		},
	})
	r.MustRegister(tools.Tool{
		Name: "tasbih_start_session", Module: "tasbih", Kind: tools.KindWrite,
		Description: "Start a new tasbih counting session for a preset (ends any active session).",
		Schema: tools.Obj(map[string]any{
			"presetId": tools.PInt("Preset id", tools.Num(1), nil),
			"target":   tools.PInt("Optional custom target (1-10000)", tools.Num(1), tools.Num(10000)),
		}, "presetId"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.StartSession(tools.IntArg(args, "presetId", 0), int(tools.IntArg(args, "target", 0)))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "tasbih_count", Module: "tasbih", Kind: tools.KindWrite,
		Description: "Increment the tasbih counter by one tap (optionally for a specific session; 0 = active session).",
		Schema: tools.Obj(map[string]any{
			"sessionId": tools.PInt("Session id (optional; 0 = active session)", tools.Num(0), nil),
		}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.Count(tools.IntArg(args, "sessionId", 0))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "tasbih_reset", Module: "tasbih", Kind: tools.KindWrite,
		Description: "Reset a tasbih session count to zero and reopen it.",
		Schema: tools.Obj(map[string]any{
			"sessionId": tools.PInt("Session id", tools.Num(1), nil),
		}, "sessionId"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.ResetSession(tools.IntArg(args, "sessionId", 0))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "tasbih_create_preset", Module: "tasbih", Kind: tools.KindWrite,
		Description: "Create a custom dhikr preset.",
		Schema: tools.Obj(map[string]any{
			"name":   tools.PStrRange("Dhikr text in Bangla or Arabic", 1, 80),
			"target": tools.PInt("Repeat target (1-10000)", tools.Num(1), tools.Num(10000)),
		}, "name", "target"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.CreatePreset(tools.StringArg(args, "name"), int(tools.IntArg(args, "target", 33)))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "tasbih_delete_preset", Module: "tasbih", Kind: tools.KindDelete,
		Description: "Delete a custom tasbih preset by id. Always requires user approval.",
		Schema: tools.Obj(map[string]any{
			"id": tools.PInt("Preset id", tools.Num(1), nil),
		}, "id"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			id := tools.IntArg(args, "id", 0)
			if err := s.DeletePreset(id); err != nil {
				return nil, err
			}
			return map[string]any{"deleted": id}, nil
		},
	})
}
