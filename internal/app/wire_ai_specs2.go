package app

import (
	"context"
	"errors"

	"islamic-guide/internal/ai/guard"
	"islamic-guide/internal/features/daily"
	"islamic-guide/internal/kernel/store"
)

func (rt *Runtime) registerTasbihSpecs(grd *guard.Executor) {
	grd.Register("tasbih_start_session", guard.Spec{
		Title: "তাসবিহ সেশন শুরু",
		Summary: func(args map[string]any) string {
			return "নতুন তাসবিহ গণনা সেশন শুরু হবে (প্রিসেট " + idLabel(guard.ArgsID(args, "presetId")) + ")"
		},
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			if row.EntityID <= 0 {
				return errors.New("tasbih session id is missing")
			}
			_, err := rt.Tasbih.EndSession(row.EntityID)
			return err
		},
	})
	grd.Register("tasbih_create_preset", guard.Spec{
		Title: "তাসবিহ প্রিসেট তৈরি",
		Summary: func(args map[string]any) string {
			return "নতুন তাসবিহ প্রিসেট: " + guard.StringArg(args, "name")
		},
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			if row.EntityID <= 0 {
				return errors.New("tasbih preset id is missing")
			}
			return rt.Tasbih.DeletePreset(row.EntityID)
		},
	})
	grd.Register("tasbih_delete_preset", guard.Spec{
		Title: "তাসবিহ প্রিসেট মুছে ফেলা",
		Summary: func(args map[string]any) string {
			return "তাসবিহ প্রিসেট " + idLabel(guard.ArgsID(args, "id")) + " মুছে ফেলা হবে"
		},
		Before: func(ctx context.Context, args map[string]any) (any, error) {
			presets, err := rt.Tasbih.ListPresets()
			if err != nil {
				return nil, err
			}
			id := guard.ArgsID(args, "id")
			for _, p := range presets {
				if p.ID == id {
					return map[string]any{"name": p.NameBn, "target": p.Target}, nil
				}
			}
			return nil, errors.New("tasbih preset not found")
		},
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			m := guardBeforeMap(row)
			_, err := rt.Tasbih.CreatePreset(guard.DecodeString(m, "name"), int(guard.DecodeInt(m, "target")))
			return err
		},
	})
}

func (rt *Runtime) registerWorshipSpecs(grd *guard.Executor) {
	grd.Register("worship_mark_prayer", guard.Spec{
		Title: "ইবাদত তালিকা হালনাগাদ",
		Summary: func(args map[string]any) string {
			return "ইবাদত আইটেম " + idLabel(guard.ArgsID(args, "itemId")) + " চিহ্নিত হবে: " + guard.StringArg(args, "status")
		},
		Before: func(ctx context.Context, args map[string]any) (any, error) {
			day, err := rt.Worship.GetDay(guard.StringArg(args, "date"))
			if err != nil {
				return nil, err
			}
			itemID := guard.ArgsID(args, "itemId")
			prev := "clear"
			for _, it := range day.Items {
				if it.ID == itemID && (it.Status == "done" || it.Status == "missed") {
					prev = it.Status
				}
			}
			return map[string]any{"date": day.Date, "itemId": itemID, "prev": prev}, nil
		},
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			m := guardBeforeMap(row)
			_, err := rt.Worship.MarkItem(guard.DecodeString(m, "date"), guard.DecodeInt(m, "itemId"), guard.DecodeString(m, "prev"))
			return err
		},
	})
	grd.Register("worship_set_qaza", guard.Spec{
		Title: "কাযা হিসাব হালনাগাদ",
		Summary: func(args map[string]any) string {
			if id := guard.ArgsID(args, "id"); id > 0 {
				return "কাযা এন্ট্রি " + idLabel(id) + " হালনাগাদ হবে"
			}
			return "নতুন কাযা এন্ট্রি যোগ হবে: " + guard.StringArg(args, "prayer")
		},
		Before: func(ctx context.Context, args map[string]any) (any, error) {
			id := guard.ArgsID(args, "id")
			if id <= 0 {
				return nil, nil
			}
			sum, err := rt.Worship.GetQazaSummary()
			if err != nil {
				return nil, err
			}
			for _, e := range sum.Entries {
				if e.ID == id {
					return map[string]any{"prayer": e.Prayer, "kind": e.Kind, "count": e.Count, "note": e.Note}, nil
				}
			}
			return nil, errors.New("qaza entry not found")
		},
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			args := guard.DecodeMap(row.ArgsJSON)
			if guard.ArgsID(args, "id") > 0 {
				m := guardBeforeMap(row)
				_, err := rt.Worship.UpdateQaza(row.EntityID, int(guard.DecodeInt(m, "count")), guard.DecodeString(m, "note"))
				return err
			}
			if row.EntityID > 0 {
				return rt.Worship.DeleteQaza(row.EntityID)
			}
			return nil
		},
	})
	grd.Register("worship_add_habit", guard.Spec{
		Title: "অভ্যাস যোগ",
		Summary: func(args map[string]any) string {
			return "নতুন অভ্যাস যোগ হবে: " + guard.StringArg(args, "name")
		},
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			if row.EntityID <= 0 {
				return errors.New("habit id is missing")
			}
			return rt.Worship.DeleteHabit(row.EntityID)
		},
	})
	grd.Register("worship_log_habit", guard.Spec{
		Title: "অভ্যাস হালনাগাদ",
		Summary: func(args map[string]any) string {
			return "অভ্যাস " + idLabel(guard.ArgsID(args, "habitId")) + " এর মান সংরক্ষণ হবে"
		},
		Before: func(ctx context.Context, args map[string]any) (any, error) {
			day, err := rt.Worship.GetDay(guard.StringArg(args, "date"))
			if err != nil {
				return nil, err
			}
			habitID := guard.ArgsID(args, "habitId")
			hist, err := rt.Worship.HabitHistory(habitID, day.Date, day.Date)
			if err != nil {
				return nil, err
			}
			prev := 0
			for _, l := range hist.Logs {
				if l.Date == day.Date {
					prev = l.Value
				}
			}
			return map[string]any{"habitId": habitID, "date": day.Date, "prev": prev}, nil
		},
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			m := guardBeforeMap(row)
			_, err := rt.Worship.LogHabit(guard.DecodeInt(m, "habitId"), guard.DecodeString(m, "date"), int(guard.DecodeInt(m, "prev")))
			return err
		},
	})
	grd.Register("worship_delete_habit", guard.Spec{
		Title: "অভ্যাস মুছে ফেলা",
		Summary: func(args map[string]any) string {
			return "অভ্যাস " + idLabel(guard.ArgsID(args, "id")) + " ও তার লগ স্থায়ীভাবে মুছে ফেলা হবে"
		},
		Before: func(ctx context.Context, args map[string]any) (any, error) {
			h, err := rt.Worship.GetHabit(guard.ArgsID(args, "id"))
			if err != nil {
				return nil, err
			}
			return map[string]any{"name": h.NameBn, "icon": h.Icon, "targetType": h.TargetType, "targetValue": h.TargetValue}, nil
		},
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			m := guardBeforeMap(row)
			_, err := rt.Worship.AddHabit(guard.DecodeString(m, "name"), guard.DecodeString(m, "icon"), guard.DecodeString(m, "targetType"), int(guard.DecodeInt(m, "targetValue")))
			return err
		},
	})
	grd.Register("worship_delete_qaza", guard.Spec{
		Title: "কাযা এন্ট্রি মুছে ফেলা",
		Summary: func(args map[string]any) string {
			return "কাযা এন্ট্রি " + idLabel(guard.ArgsID(args, "id")) + " স্থায়ীভাবে মুছে ফেলা হবে"
		},
		Before: func(ctx context.Context, args map[string]any) (any, error) {
			sum, err := rt.Worship.GetQazaSummary()
			if err != nil {
				return nil, err
			}
			id := guard.ArgsID(args, "id")
			for _, e := range sum.Entries {
				if e.ID == id {
					return map[string]any{"prayer": e.Prayer, "kind": e.Kind, "count": e.Count, "note": e.Note}, nil
				}
			}
			return nil, errors.New("qaza entry not found")
		},
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			m := guardBeforeMap(row)
			_, err := rt.Worship.AddQaza(guard.DecodeString(m, "prayer"), guard.DecodeString(m, "kind"), int(guard.DecodeInt(m, "count")), guard.DecodeString(m, "note"))
			return err
		},
	})
}

func (rt *Runtime) registerDailySpecs(grd *guard.Executor) {
	grd.Register("daily_toggle_saved", guard.Spec{
		Title: "দৈনিক কার্ড সংরক্ষণ",
		Summary: func(args map[string]any) string {
			return "দৈনিক " + guard.StringArg(args, "kind") + " সংরক্ষণ অবস্থা পরিবর্তন হবে"
		},
		Before: func(ctx context.Context, args map[string]any) (any, error) {
			card, err := rt.Daily.GetByDate(guard.StringArg(args, "date"))
			if err != nil {
				return nil, err
			}
			return map[string]any{"date": card.Date, "kind": guard.StringArg(args, "kind")}, nil
		},
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			m := guardBeforeMap(row)
			_, err := rt.Daily.ToggleSaved(guard.DecodeString(m, "date"), guard.DecodeString(m, "kind"))
			return err
		},
	})
	grd.Register("daily_set_reminder", guard.Spec{
		Title: "দৈনিক অনুস্মারক নির্ধারণ",
		Summary: func(args map[string]any) string {
			return "দৈনিক অনুস্মারক সেটিংস পরিবর্তন হবে"
		},
		Before: func(ctx context.Context, args map[string]any) (any, error) {
			r := rt.Daily.GetReminderSettings()
			return map[string]any{"enabled": r.Enabled, "time": r.Time}, nil
		},
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			m := guardBeforeMap(row)
			_, err := rt.Daily.SetReminderSettings(daily.ReminderSettings{Enabled: guard.DecodeBool(m, "enabled"), Time: guard.DecodeString(m, "time")})
			return err
		},
	})
}

func (rt *Runtime) registerPrayerSpecs(grd *guard.Executor) {
	grd.Register("prayer_set_location", guard.Spec{
		Title: "নামাজের স্থান পরিবর্তন",
		Summary: func(args map[string]any) string {
			if city := guard.StringArg(args, "cityId"); city != "" {
				return "নামাজের স্থান নির্ধারণ হবে: " + city
			}
			return "নামাজের স্থানাঙ্ক পরিবর্তন হবে"
		},
		Before: func(ctx context.Context, args map[string]any) (any, error) {
			s, err := rt.Prayer.GetSettings()
			if err != nil {
				return nil, err
			}
			return map[string]any{"locationId": s.LocationID, "manual": s.Manual, "nameBn": s.NameBn, "lat": s.Lat, "lon": s.Lon, "timezone": s.Timezone}, nil
		},
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			m := guardBeforeMap(row)
			if guard.DecodeBool(m, "manual") {
				_, err := rt.Prayer.SetManualLocation(guard.DecodeString(m, "nameBn"), floatOf(m["lat"]), floatOf(m["lon"]), guard.DecodeString(m, "timezone"))
				return err
			}
			_, err := rt.Prayer.SetLocationCity(guard.DecodeString(m, "locationId"))
			return err
		},
	})
	grd.Register("prayer_set_method", guard.Spec{
		Title: "নামাজের হিসাব পদ্ধতি পরিবর্তন",
		Summary: func(args map[string]any) string {
			return "নামাজের হিসাব পদ্ধতি পরিবর্তন হবে: " + guard.StringArg(args, "method")
		},
		Before: func(ctx context.Context, args map[string]any) (any, error) {
			s, err := rt.Prayer.GetSettings()
			if err != nil {
				return nil, err
			}
			return map[string]any{
				"method": s.Method, "madhab": s.Madhab, "highLat": s.HighLat,
				"fajrAngle": s.FajrAngle, "ishaAngle": s.IshaAngle, "ishaMinutes": s.IshaMinutes,
			}, nil
		},
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			m := guardBeforeMap(row)
			fa, ia, im := floatOf(m["fajrAngle"]), floatOf(m["ishaAngle"]), int(guard.DecodeInt(m, "ishaMinutes"))
			_, err := rt.Prayer.SetMethod(guard.DecodeString(m, "method"), guard.DecodeString(m, "madhab"), guard.DecodeString(m, "highLat"), &fa, &ia, &im)
			return err
		},
	})
}

func floatOf(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case int64:
		return float64(n)
	}
	return 0
}
