package widgets

import (
	"context"
	"testing"

	"islamic-guide/internal/kernel/tools"
)

func TestToolsRegisterAndValidate(t *testing.T) {
	h := newHarness(t)
	reg := tools.NewRegistry()
	registerReadTools(reg, h.svc)
	registerWriteTools(reg, h.svc)
	for _, name := range []string{
		"widgets_list_kinds", "widgets_list_instances", "widgets_get_snapshot",
		"widgets_add", "widgets_configure", "widgets_remove",
	} {
		if _, err := reg.Get(name); err != nil {
			t.Fatalf("tool %s missing: %v", name, err)
		}
	}
	ctx := context.Background()
	env := reg.Call(ctx, "widgets_list_kinds", map[string]any{})
	if !env.OK {
		t.Fatalf("list kinds failed: %+v", env)
	}
	env = reg.Call(ctx, "widgets_add", map[string]any{
		"kind": "prayer_times", "size": "L", "options": map[string]any{"showSunrise": true},
	})
	if !env.OK {
		t.Fatalf("add via tool failed: %+v", env)
	}
	added, ok := env.Data.(Instance)
	if !ok || added.Kind != "prayer_times" || added.Size != "L" || added.Options["showSunrise"] != true {
		t.Fatalf("added = %+v", env.Data)
	}
	env = reg.Call(ctx, "widgets_get_snapshot", map[string]any{"id": added.ID})
	if !env.OK {
		t.Fatalf("get snapshot failed: %+v", env)
	}
	env = reg.Call(ctx, "widgets_configure", map[string]any{"id": added.ID, "theme": "dark", "enabled": false})
	if !env.OK {
		t.Fatalf("configure failed: %+v", env)
	}
	if inst, _ := h.svc.GetInstance(added.ID); inst.Theme != "dark" || inst.Enabled {
		t.Fatalf("configured instance = %+v", inst)
	}
	env = reg.Call(ctx, "widgets_add", map[string]any{"kind": "nope"})
	if env.OK || env.Error == "" {
		t.Fatalf("unknown kind should fail: %+v", env)
	}
	env = reg.Call(ctx, "widgets_remove", map[string]any{"id": added.ID})
	if !env.OK {
		t.Fatalf("remove failed: %+v", env)
	}
	env = reg.Call(ctx, "widgets_list_instances", map[string]any{})
	if !env.OK {
		t.Fatalf("list instances failed: %+v", env)
	}
}
