package backup

import (
	"context"
	"testing"
	"time"

	"islamic-guide/internal/kernel/scheduler"
	"islamic-guide/internal/kernel/tools"
)

func TestBackupToolsRegisteredWithExpectedKinds(t *testing.T) {
	env := newTestEnv(t)
	reg := tools.NewRegistry()
	m := NewModule(env.svc)
	m.RegisterTools(reg)

	wantKinds := map[string]tools.Kind{
		"backup_list":   tools.KindRead,
		"backup_status": tools.KindRead,
		"backup_now":    tools.KindWrite,
	}
	for name, kind := range wantKinds {
		tool, err := reg.Get(name)
		if err != nil {
			t.Fatalf("tool %s not registered: %v", name, err)
		}
		if tool.Kind != kind {
			t.Fatalf("tool %s kind = %q, want %q", name, tool.Kind, kind)
		}
		if tool.Module != "backup" {
			t.Fatalf("tool %s module = %q", name, tool.Module)
		}
		if tool.Description == "" {
			t.Fatalf("tool %s has no description", name)
		}
	}

	// backup_status works through the registry with an empty args object.
	res := reg.Call(context.Background(), "backup_status", map[string]any{})
	if !res.OK {
		t.Fatalf("backup_status failed: %+v", res)
	}
	status, ok := res.Data.(Status)
	if !ok {
		t.Fatalf("backup_status data type = %T", res.Data)
	}
	if status.Backups != 0 || status.Config.Retention != DefaultRetention {
		t.Fatalf("unexpected status: %+v", status)
	}

	// backup_now creates an archive.
	res = reg.Call(context.Background(), "backup_now", map[string]any{})
	if !res.OK {
		t.Fatalf("backup_now failed: %+v", res)
	}
	item, ok := res.Data.(Item)
	if !ok || item.Path == "" {
		t.Fatalf("backup_now data = %#v", res.Data)
	}

	// backup_list now lists it.
	res = reg.Call(context.Background(), "backup_list", map[string]any{})
	if !res.OK {
		t.Fatalf("backup_list failed: %+v", res)
	}
	items, ok := res.Data.([]Item)
	if !ok || len(items) != 1 || items[0].FileName != item.FileName {
		t.Fatalf("backup_list data = %#v", res.Data)
	}
}

func TestBackupModuleRegistersScheduledJob(t *testing.T) {
	env := newTestEnv(t)
	if _, err := env.svc.SetAuto(true, "02:00"); err != nil {
		t.Fatal(err)
	}
	sch := scheduler.New()
	m := NewModule(env.svc)
	m.SetScheduler(sch)
	if err := m.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := sch.RunNow(context.Background(), "backup_auto"); err != nil {
		t.Fatalf("backup_auto job failed: %v", err)
	}
	items, err := env.svc.ListBackups()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Trigger != TriggerScheduled {
		t.Fatalf("job did not create scheduled backup: %+v", items)
	}
	statuses := sch.Statuses()
	found := false
	for _, st := range statuses {
		if st.Name == "backup_auto" {
			found = true
			if st.RunCount != 1 || st.LastError != "" {
				t.Fatalf("unexpected job status: %+v", st)
			}
			if st.IntervalS != 60 {
				t.Fatalf("job interval = %d seconds, want 60", st.IntervalS)
			}
		}
	}
	if !found {
		t.Fatalf("backup_auto job missing from scheduler: %+v", statuses)
	}
}

func TestValidateBackupOnValidArchiveDoesNotMutate(t *testing.T) {
	env := newTestEnv(t)
	item := env.mustBackup(t)
	before, err := env.svc.ListBackups()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		v := env.svc.ValidateBackup(item.Path)
		if !v.OK {
			t.Fatalf("validate %d failed: %+v", i, v)
		}
		if v.FileName != item.FileName || v.SizeBytes != item.SizeBytes {
			t.Fatalf("validation metadata mismatch: %+v", v)
		}
	}
	after, err := env.svc.ListBackups()
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != len(before) || after[0].Path != before[0].Path {
		t.Fatalf("validation changed backups: before=%+v after=%+v", before, after)
	}
	// Ensure the service clock helper is stable across calls.
	env.setNow(time.Date(2026, 12, 20, 10, 0, 0, 0, time.Local))
	if env.svc.Config().AutoTime != DefaultAutoTime {
		t.Fatalf("default auto time = %q", env.svc.Config().AutoTime)
	}
}
