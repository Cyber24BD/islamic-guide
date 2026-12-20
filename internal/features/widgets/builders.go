package widgets

import (
	"fmt"
	"time"
)

type kindSpec struct {
	info  KindInfo
	build func(c *buildCtx) (buildResult, error)
}

type buildResult struct {
	data any
	next time.Time
	// tz overrides the snapshot timezone when the builder resolves a more
	// specific one (the prayer builder uses the prayer settings timezone).
	tz string
}

type buildCtx struct {
	now     time.Time
	loc     *time.Location
	tz      string
	date    string
	options map[string]any
	deps    Deps
}

func kindSpecs() []kindSpec {
	return []kindSpec{
		prayerSpec(),
		dailySpec(),
		readingSpec(),
		tasbihSpec(),
		worshipSpec(),
		hijriSpec(),
	}
}

func kindByID(id string) (kindSpec, bool) {
	for _, sp := range kindSpecs() {
		if sp.info.ID == id {
			return sp, true
		}
	}
	return kindSpec{}, false
}

func listKinds() []KindInfo {
	specs := kindSpecs()
	out := make([]KindInfo, 0, len(specs))
	for _, sp := range specs {
		out = append(out, sp.info)
	}
	return out
}

// normalizeOptions merges provided options over the kind defaults and rejects
// unknown keys or wrong value types.
func normalizeOptions(info KindInfo, provided map[string]any) (map[string]any, error) {
	out := make(map[string]any, len(info.DefaultOptions))
	for k, v := range info.DefaultOptions {
		out[k] = v
	}
	for k, v := range provided {
		def, ok := info.DefaultOptions[k]
		if !ok {
			return nil, fmt.Errorf("%w: unknown option %q for %s", ErrValidation, k, info.ID)
		}
		switch def.(type) {
		case bool:
			b, ok := v.(bool)
			if !ok {
				return nil, fmt.Errorf("%w: option %q must be a boolean", ErrValidation, k)
			}
			out[k] = b
		case string:
			str, ok := v.(string)
			if !ok {
				return nil, fmt.Errorf("%w: option %q must be a string", ErrValidation, k)
			}
			if k == "show" && str != "both" && str != "ayah" && str != "hadith" {
				return nil, fmt.Errorf("%w: option %q must be both, ayah or hadith", ErrValidation, k)
			}
			out[k] = str
		default:
			out[k] = v
		}
	}
	return out, nil
}

func boolOption(opts map[string]any, key string, fallback bool) bool {
	if v, ok := opts[key].(bool); ok {
		return v
	}
	return fallback
}

func stringOption(opts map[string]any, key, fallback string) string {
	if v, ok := opts[key].(string); ok && v != "" {
		return v
	}
	return fallback
}

// nextMidnight returns the start of the next local day in loc.
func nextMidnight(now time.Time, loc *time.Location) time.Time {
	n := now.In(loc)
	return time.Date(n.Year(), n.Month(), n.Day()+1, 0, 0, 0, 0, loc)
}

func (s *Service) buildSnapshot(inst Instance, now time.Time) (Snapshot, error) {
	spec, ok := kindByID(inst.Kind)
	if !ok {
		return Snapshot{}, fmt.Errorf("%w: unknown kind %q", ErrValidation, inst.Kind)
	}
	opts, err := normalizeOptions(spec.info, inst.Options)
	if err != nil {
		return Snapshot{}, err
	}
	loc := s.location()
	ctx := &buildCtx{
		now:     now,
		loc:     loc,
		tz:      loc.String(),
		date:    now.In(loc).Format("2006-01-02"),
		options: opts,
		deps:    s.deps,
	}
	res, err := spec.build(ctx)
	if err != nil {
		return Snapshot{}, err
	}
	tz := ctx.tz
	if res.tz != "" {
		tz = res.tz
	}
	return Snapshot{
		InstanceID:    inst.ID,
		Kind:          inst.Kind,
		Version:       SnapshotVersion,
		GeneratedAt:   now.UTC().Format(time.RFC3339),
		Timezone:      tz,
		NextRefreshAt: res.next.UTC().Format(time.RFC3339),
		Options:       opts,
		Data:          res.data,
	}, nil
}
