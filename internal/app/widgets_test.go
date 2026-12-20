package app_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"islamic-guide/internal/features/widgets"
)

func TestRuntimeWidgetsBuildRealSnapshots(t *testing.T) {
	rt := startTestRuntime(t)
	if kinds := rt.Widgets.ListKinds(); len(kinds) != 6 {
		t.Fatalf("kinds = %d", len(kinds))
	}
	prayer, err := rt.Widgets.Add(widgets.AddInput{Kind: "prayer_times"})
	if err != nil {
		t.Fatal(err)
	}
	snap, err := rt.Widgets.GetSnapshot(prayer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if snap.Kind != "prayer_times" || snap.NextRefreshAt == "" || snap.Timezone == "" {
		t.Fatalf("prayer snapshot header = %+v", snap)
	}
	raw, _ := json.Marshal(snap.Data)
	var pdata widgets.PrayerData
	if err := json.Unmarshal(raw, &pdata); err != nil {
		t.Fatal(err)
	}
	if len(pdata.Days) != widgets.WindowDays || pdata.Days[0].Times["fajr"] == "" || pdata.Days[1].Times["isha"] == "" {
		t.Fatalf("prayer data = %+v", pdata)
	}
	daily, err := rt.Widgets.Add(widgets.AddInput{Kind: "daily_card"})
	if err != nil {
		t.Fatal(err)
	}
	dsnap, err := rt.Widgets.GetSnapshot(daily.ID)
	if err != nil {
		t.Fatal(err)
	}
	draw, _ := json.Marshal(dsnap.Data)
	var ddata widgets.DailyData
	if err := json.Unmarshal(draw, &ddata); err != nil {
		t.Fatal(err)
	}
	if len(ddata.Days) != widgets.WindowDays || ddata.Days[0].Ayah == nil || ddata.Days[0].Ayah.Reference == "" {
		t.Fatalf("daily data = %+v", ddata.Days[0])
	}
	if _, err := os.Stat(filepath.Join(rt.Paths.Widgets, prayer.ID+".json")); err != nil {
		t.Fatalf("snapshot file missing: %v", err)
	}
	env := rt.Tools.Call(context.Background(), "widgets_list_instances", map[string]any{})
	if !env.OK {
		t.Fatalf("widgets_list_instances failed: %+v", env)
	}
	if err := rt.Widgets.Remove(prayer.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(rt.Paths.Widgets, prayer.ID+".json")); !os.IsNotExist(err) {
		t.Fatal("snapshot file should be removed")
	}
}
