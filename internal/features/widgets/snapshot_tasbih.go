package widgets

import "errors"

// TasbihData is the data payload of the tasbih_quick widget kind.
type TasbihData struct {
	Active     bool   `json:"active"`
	DhikrName  string `json:"dhikrName,omitempty"`
	Count      int    `json:"count"`
	Target     int    `json:"target"`
	TodayCount int    `json:"todayCount"`
	TotalCount int    `json:"totalCount"`
}

func tasbihSpec() kindSpec {
	return kindSpec{
		info: KindInfo{
			ID:             "tasbih_quick",
			NameBn:         "তাসবিহ কাউন্টার",
			DescriptionBn:  "চলমান তাসবিহ সেশন বা আজকের মোট জিকির এক নজরে।",
			DefaultOptions: map[string]any{},
			DefaultSize:    "S",
			Sizes:          Sizes,
		},
		build: buildTasbih,
	}
}

func buildTasbih(c *buildCtx) (buildResult, error) {
	if c.deps.Tasbih == nil {
		return buildResult{}, errors.New("widgets: tasbih port unavailable")
	}
	ov, err := c.deps.Tasbih.Overview()
	if err != nil {
		return buildResult{}, err
	}
	data := TasbihData{TodayCount: ov.TodayCount, TotalCount: ov.TotalCount}
	if ov.Active != nil {
		data.Active = true
		data.DhikrName = ov.Active.DhikrName
		data.Count = ov.Active.Count
		data.Target = ov.Active.Target
	}
	return buildResult{data: data, next: nextMidnight(c.now, c.loc)}, nil
}
