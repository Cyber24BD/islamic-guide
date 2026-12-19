package calendar

import (
	"context"

	"islamic-guide/internal/kernel/tools"
)

func eventSchemaProps() map[string]any {
	return map[string]any{
		"title":           tools.PStrRange("Event title", 1, 200),
		"description":     tools.PStr("Optional description"),
		"startDate":       tools.PStr("Gregorian start date YYYY-MM-DD (for gregorian basis)"),
		"startTime":       tools.PStr("Start time HH:MM 24-hour (optional, timed events only)"),
		"endDate":         tools.PStr("Gregorian end date YYYY-MM-DD (optional, defaults to startDate)"),
		"allDay":          tools.PBool("Whether the event is all-day (default: true when startTime is omitted)"),
		"basis":           tools.PEnum("Date basis", "gregorian", "hijri"),
		"hijriYear":       tools.PInt("Hijri year 1343-1500 (optional for hijri basis, default current year)", tools.Num(0), tools.Num(1500)),
		"hijriMonth":      tools.PInt("Hijri month 1-12 (required for hijri basis)", tools.Num(1), tools.Num(12)),
		"hijriDay":        tools.PInt("Hijri day 1-30 (required for hijri basis)", tools.Num(1), tools.Num(30)),
		"reminderMinutes": tools.PInt("Minutes before start to remind (0 = no reminder, max 10080)", tools.Num(0), tools.Num(10080)),
		"color":           tools.PStr("Optional palette color name (e.g. emerald, amber, sky)"),
		"tag":             tools.PStr("Optional tag"),
	}
}

func boolArgOr(args map[string]any, key string, fallback bool) bool {
	raw, ok := args[key]
	if !ok || raw == nil {
		return fallback
	}
	if b, ok := raw.(bool); ok {
		return b
	}
	return fallback
}

func eventInputFromArgs(args map[string]any) EventInput {
	startTime := tools.StringArg(args, "startTime")
	return EventInput{
		Title:           tools.StringArg(args, "title"),
		Description:     tools.StringArg(args, "description"),
		StartDate:       tools.StringArg(args, "startDate"),
		StartTime:       startTime,
		EndDate:         tools.StringArg(args, "endDate"),
		AllDay:          boolArgOr(args, "allDay", startTime == ""),
		Basis:           tools.StringArg(args, "basis"),
		HijriYear:       int(tools.IntArg(args, "hijriYear", 0)),
		HijriMonth:      int(tools.IntArg(args, "hijriMonth", 0)),
		HijriDay:        int(tools.IntArg(args, "hijriDay", 0)),
		ReminderMinutes: int(tools.IntArg(args, "reminderMinutes", 0)),
		Color:           tools.StringArg(args, "color"),
		Tag:             tools.StringArg(args, "tag"),
	}
}

func hasArg(args map[string]any, key string) bool {
	_, ok := args[key]
	return ok
}

// mergeEventArgs overlays the provided tool arguments on top of an existing event.
func mergeEventArgs(cur Event, args map[string]any) EventInput {
	in := EventInput{
		Title: cur.Title, Description: cur.Description, StartDate: cur.StartDate, StartTime: cur.StartTime,
		EndDate: cur.EndDate, AllDay: cur.AllDay, Basis: cur.Basis, HijriYear: cur.HijriYear,
		HijriMonth: cur.HijriMonth, HijriDay: cur.HijriDay, ReminderMinutes: cur.ReminderMinutes,
		Color: cur.Color, Tag: cur.Tag,
	}
	if hasArg(args, "title") {
		in.Title = tools.StringArg(args, "title")
	}
	if hasArg(args, "description") {
		in.Description = tools.StringArg(args, "description")
	}
	if hasArg(args, "startDate") {
		in.StartDate = tools.StringArg(args, "startDate")
	}
	if hasArg(args, "startTime") {
		in.StartTime = tools.StringArg(args, "startTime")
	}
	if hasArg(args, "endDate") {
		in.EndDate = tools.StringArg(args, "endDate")
	}
	if hasArg(args, "allDay") {
		in.AllDay = boolArgOr(args, "allDay", in.AllDay)
	} else if hasArg(args, "startTime") {
		in.AllDay = tools.StringArg(args, "startTime") == ""
	}
	if hasArg(args, "basis") {
		in.Basis = tools.StringArg(args, "basis")
	}
	if hasArg(args, "hijriYear") {
		in.HijriYear = int(tools.IntArg(args, "hijriYear", 0))
	}
	if hasArg(args, "hijriMonth") {
		in.HijriMonth = int(tools.IntArg(args, "hijriMonth", 0))
	}
	if hasArg(args, "hijriDay") {
		in.HijriDay = int(tools.IntArg(args, "hijriDay", 0))
	}
	if hasArg(args, "reminderMinutes") {
		in.ReminderMinutes = int(tools.IntArg(args, "reminderMinutes", 0))
	}
	if hasArg(args, "color") {
		in.Color = tools.StringArg(args, "color")
	}
	if hasArg(args, "tag") {
		in.Tag = tools.StringArg(args, "tag")
	}
	return in
}

func registerTools(r *tools.Registry, s *Service) {
	r.MustRegister(tools.Tool{
		Name: "calendar_hijri_today", Module: "calendar", Kind: tools.KindRead,
		Description: "Get today's Hijri date with Bangla month/weekday names, formatted label and Bangla calendar date.",
		Schema:      tools.Obj(map[string]any{}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.HijriToday()
		},
	})
	r.MustRegister(tools.Tool{
		Name: "calendar_convert_date", Module: "calendar", Kind: tools.KindRead,
		Description: "Convert a date between Gregorian (YYYY-MM-DD) and Hijri calendars, returning Hijri, Bangla date and any observances.",
		Schema: tools.Obj(map[string]any{
			"date": tools.PStrRange("Date in YYYY-MM-DD format (Hijri years 1343-1500 or supported Gregorian)", 8, 10),
			"from": tools.PEnum("Calendar the date is given in (default gregorian)", "gregorian", "hijri"),
		}, "date"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.ConvertDate(tools.StringArg(args, "date"), tools.StringArg(args, "from"))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "calendar_list_events", Module: "calendar", Kind: tools.KindRead,
		Description: "List calendar events overlapping a Gregorian date range (both bounds optional).",
		Schema: tools.Obj(map[string]any{
			"from": tools.PStr("Start date YYYY-MM-DD (optional)"),
			"to":   tools.PStr("End date YYYY-MM-DD (optional)"),
		}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.ListEvents(tools.StringArg(args, "from"), tools.StringArg(args, "to"))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "calendar_get_event", Module: "calendar", Kind: tools.KindRead,
		Description: "Get one calendar event by id.",
		Schema: tools.Obj(map[string]any{
			"id": tools.PInt("Event id", tools.Num(1), nil),
		}, "id"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.GetEvent(tools.IntArg(args, "id", 0))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "calendar_list_observances", Module: "calendar", Kind: tools.KindRead,
		Description: "List Islamic observance dates (Ramadan, Eid, Ashura, etc.) for a Hijri year with Gregorian dates.",
		Schema: tools.Obj(map[string]any{
			"hijriYear": tools.PInt("Hijri year 1343-1500 (optional, default current Hijri year)", tools.Num(1343), tools.Num(1500)),
		}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.ListObservances(int(tools.IntArg(args, "hijriYear", 0)))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "calendar_create_event", Module: "calendar", Kind: tools.KindWrite,
		Description: "Create a calendar event by Gregorian date (startDate) or Hijri date (basis=hijri with hijriMonth, hijriDay, optional hijriYear) with optional reminder.",
		Schema:      tools.Obj(eventSchemaProps(), "title"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.CreateEvent(eventInputFromArgs(args))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "calendar_update_event", Module: "calendar", Kind: tools.KindWrite,
		Description: "Update fields of an existing calendar event; omitted fields keep their current values.",
		Schema: func() map[string]any {
			props := eventSchemaProps()
			props["id"] = tools.PInt("Event id", tools.Num(1), nil)
			return tools.Obj(props, "id")
		}(),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			id := tools.IntArg(args, "id", 0)
			cur, err := s.GetEvent(id)
			if err != nil {
				return nil, err
			}
			return s.UpdateEvent(id, mergeEventArgs(cur, args))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "calendar_delete_event", Module: "calendar", Kind: tools.KindDelete,
		Description: "Permanently delete a calendar event by id. Always requires user approval.",
		Schema: tools.Obj(map[string]any{
			"id": tools.PInt("Event id", tools.Num(1), nil),
		}, "id"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			id := tools.IntArg(args, "id", 0)
			if err := s.DeleteEvent(id); err != nil {
				return nil, err
			}
			return map[string]any{"deleted": id}, nil
		},
	})
}
