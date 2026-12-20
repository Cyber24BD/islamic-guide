package widgets

import (
	"context"

	"islamic-guide/internal/kernel/tools"
)

func widgetOptionsSchema() map[string]any {
	return map[string]any{
		"type":        "object",
		"description": "Kind-specific options (showSunrise for prayer_times; show for daily_card).",
		"properties": map[string]any{
			"showSunrise": tools.PBool("Show sunrise time (prayer_times)"),
			"show":        tools.PEnum("What to show (daily_card)", "both", "ayah", "hadith"),
		},
		"additionalProperties": false,
	}
}

func optionsArg(args map[string]any) map[string]any {
	if v, ok := args["options"].(map[string]any); ok {
		return v
	}
	return nil
}

func registerWriteTools(r *tools.Registry, s *Service) {
	r.MustRegister(tools.Tool{
		Name: "widgets_add", Module: "widgets", Kind: tools.KindWrite,
		Description: "Add a widget instance for a widget kind and write its first snapshot.",
		Schema: tools.Obj(map[string]any{
			"kind":    tools.PStrRange("Widget kind id from widgets_list_kinds", 1, 40),
			"size":    tools.PEnum("Footprint size", "S", "M", "L"),
			"theme":   tools.PEnum("Theme", "system", "light", "dark"),
			"options": widgetOptionsSchema(),
		}, "kind"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.Add(AddInput{
				Kind: tools.StringArg(args, "kind"), Size: tools.StringArg(args, "size"),
				Theme: tools.StringArg(args, "theme"), Options: optionsArg(args),
			})
		},
	})
	r.MustRegister(tools.Tool{
		Name: "widgets_configure", Module: "widgets", Kind: tools.KindWrite,
		Description: "Update a widget instance's size, theme, options, position or enabled state, then rebuild its snapshot.",
		Schema: tools.Obj(map[string]any{
			"id":      tools.PStrRange("Widget instance id", 1, 64),
			"size":    tools.PEnum("Footprint size", "S", "M", "L"),
			"theme":   tools.PEnum("Theme", "system", "light", "dark"),
			"enabled": tools.PBool("Enable or disable the widget"),
			"options": widgetOptionsSchema(),
		}, "id"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			in := ConfigureInput{
				Size: tools.StringArg(args, "size"), Theme: tools.StringArg(args, "theme"),
				Options: optionsArg(args),
			}
			if v, ok := args["enabled"].(bool); ok {
				in.Enabled = &v
			}
			return s.Configure(tools.StringArg(args, "id"), in)
		},
	})
	r.MustRegister(tools.Tool{
		Name: "widgets_remove", Module: "widgets", Kind: tools.KindDelete,
		Description: "Remove a widget instance and delete its snapshot. Always requires user approval.",
		Schema: tools.Obj(map[string]any{
			"id": tools.PStrRange("Widget instance id", 1, 64),
		}, "id"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			id := tools.StringArg(args, "id")
			if err := s.Remove(id); err != nil {
				return nil, err
			}
			return map[string]any{"deleted": id}, nil
		},
	})
}
