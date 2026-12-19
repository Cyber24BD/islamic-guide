package prayer

import (
	"context"
	"strings"

	"islamic-guide/internal/kernel/tools"
)

func optNum(desc string) map[string]any {
	return map[string]any{"type": "number", "description": desc}
}

func pNum(desc string, min, max float64) map[string]any {
	return map[string]any{"type": "number", "description": desc, "minimum": min, "maximum": max}
}

func registerTools(r *tools.Registry, s *Service) {
	r.MustRegister(tools.Tool{
		Name: "prayer_times_for_date", Module: "prayer", Kind: tools.KindRead,
		Description: "Get prayer times for the configured location on a date (YYYY-MM-DD, empty for today).",
		Schema: tools.Obj(map[string]any{
			"date": tools.PStr("Gregorian date YYYY-MM-DD (optional)"),
		}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.GetTimes(tools.StringArg(args, "date"))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "prayer_month", Module: "prayer", Kind: tools.KindRead,
		Description: "Get prayer times for every day of a Gregorian month.",
		Schema: tools.Obj(map[string]any{
			"year":  tools.PInt("Year", tools.Num(1900), tools.Num(2200)),
			"month": tools.PInt("Month (1-12)", tools.Num(1), tools.Num(12)),
		}, "year", "month"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.GetMonth(int(tools.IntArg(args, "year", 0)), int(tools.IntArg(args, "month", 0)))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "prayer_qibla", Module: "prayer", Kind: tools.KindRead,
		Description: "Get the qibla bearing and distance to Makkah for the saved location or given coordinates.",
		Schema: tools.Obj(map[string]any{
			"lat": optNum("Latitude (optional, requires lon)"),
			"lon": optNum("Longitude (optional, requires lat)"),
		}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			if _, ok := args["lat"]; ok {
				latF, _ := args["lat"].(float64)
				lonF, _ := args["lon"].(float64)
				return s.QiblaAt(latF, lonF)
			}
			return s.GetQibla()
		},
	})
	r.MustRegister(tools.Tool{
		Name: "prayer_get_settings", Module: "prayer", Kind: tools.KindRead,
		Description: "Get current prayer calculation settings, location and reminder configuration.",
		Schema:      tools.Obj(map[string]any{}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.GetSettings()
		},
	})
	r.MustRegister(tools.Tool{
		Name: "prayer_list_cities", Module: "prayer", Kind: tools.KindRead,
		Description: "Search the built-in city list by Bangla or English name.",
		Schema: tools.Obj(map[string]any{
			"query": tools.PStr("Search text (optional)"),
		}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.ListCities(tools.StringArg(args, "query")), nil
		},
	})
	r.MustRegister(tools.Tool{
		Name: "prayer_set_location", Module: "prayer", Kind: tools.KindWrite,
		Description: "Set the prayer location from a city id, or from custom latitude, longitude and timezone.",
		Schema: tools.Obj(map[string]any{
			"cityId":   tools.PStr("City id from prayer_list_cities (e.g. bd-dhaka)"),
			"name":     tools.PStrRange("Location label (manual)", 1, 80),
			"lat":      optNum("Latitude -90..90"),
			"lon":      optNum("Longitude -180..180"),
			"timezone": tools.PStr("IANA timezone, e.g. Asia/Dhaka"),
		}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			if id := strings.TrimSpace(tools.StringArg(args, "cityId")); id != "" {
				return s.SetLocationCity(id)
			}
			latF, okLat := args["lat"].(float64)
			lonF, okLon := args["lon"].(float64)
			if !okLat || !okLon {
				return nil, ErrInvalidArgs("lat and lon are required without cityId")
			}
			return s.SetManualLocation(tools.StringArg(args, "name"), latF, lonF, tools.StringArg(args, "timezone"))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "prayer_set_method", Module: "prayer", Kind: tools.KindWrite,
		Description: "Update prayer calculation method, Asr madhab, high-latitude rule and optional custom angles.",
		Schema: tools.Obj(map[string]any{
			"method":      tools.PEnum("Calculation method", "ifb", "mwl", "umm_al_qura", "karachi", "isna", "egypt", "custom"),
			"madhab":      tools.PEnum("Asr madhab", "hanafi", "shafi"),
			"highLat":     tools.PEnum("High-latitude rule", "none", "middle_of_night", "seventh_of_night", "angle_based"),
			"fajrAngle":   pNum("Fajr angle (0-30, optional)", 0, 30),
			"ishaAngle":   pNum("Isha angle (0-30, optional)", 0, 30),
			"ishaMinutes": tools.PInt("Isha minutes after Maghrib (0-180, optional)", tools.Num(0), tools.Num(180)),
		}, "method"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			var fa, ia *float64
			var im *int
			if v, ok := args["fajrAngle"].(float64); ok {
				fa = &v
			}
			if v, ok := args["ishaAngle"].(float64); ok {
				ia = &v
			}
			if v, ok := args["ishaMinutes"].(float64); ok {
				n := int(v)
				im = &n
			}
			return s.SetMethod(tools.StringArg(args, "method"), tools.StringArg(args, "madhab"), tools.StringArg(args, "highLat"), fa, ia, im)
		},
	})
}

// ErrInvalidArgs is a small typed validation error for tool handlers.
type invalidArgs string

func (e invalidArgs) Error() string { return string(e) }

// ErrInvalidArgs builds a validation error with a clear message.
func ErrInvalidArgs(msg string) error { return invalidArgs(msg) }
