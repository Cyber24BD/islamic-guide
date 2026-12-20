package widgets

import (
	"context"

	"islamic-guide/internal/kernel/tools"
)

func registerReadTools(r *tools.Registry, s *Service) {
	r.MustRegister(tools.Tool{
		Name: "widgets_list_kinds", Module: "widgets", Kind: tools.KindRead,
		Description: "List the widget kinds that can be added, with Bangla labels, default size and default options.",
		Schema:      tools.Obj(map[string]any{}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.ListKinds(), nil
		},
	})
	r.MustRegister(tools.Tool{
		Name: "widgets_list_instances", Module: "widgets", Kind: tools.KindRead,
		Description: "List every configured widget instance with its kind, options, size, theme, position and last refresh time.",
		Schema:      tools.Obj(map[string]any{}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.ListInstances()
		},
	})
	r.MustRegister(tools.Tool{
		Name: "widgets_get_snapshot", Module: "widgets", Kind: tools.KindRead,
		Description: "Get the precomputed JSON snapshot for one widget instance. Rebuilds it when the snapshot file is missing or unreadable.",
		Schema: tools.Obj(map[string]any{
			"id": tools.PStrRange("Widget instance id", 1, 64),
		}, "id"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.GetSnapshot(tools.StringArg(args, "id"))
		},
	})
}
