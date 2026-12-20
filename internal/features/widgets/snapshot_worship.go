package widgets

import "errors"

// WorshipData is the data payload of the worship_summary widget kind.
type WorshipData struct {
	Date          string `json:"date"`
	FarzDone      int    `json:"farzDone"`
	FarzTotal     int    `json:"farzTotal"`
	QazaRemaining int    `json:"qazaRemaining"`
	HabitsDone    int    `json:"habitsDone"`
	HabitsTotal   int    `json:"habitsTotal"`
}

func worshipSpec() kindSpec {
	return kindSpec{
		info: KindInfo{
			ID:             "worship_summary",
			NameBn:         "ইবাদতের সারসংক্ষেপ",
			DescriptionBn:  "আজকের ফরজ, কাজা ও অভ্যাসের অগ্রগতি।",
			DefaultOptions: map[string]any{},
			DefaultSize:    "S",
			Sizes:          Sizes,
		},
		build: buildWorship,
	}
}

func buildWorship(c *buildCtx) (buildResult, error) {
	if c.deps.Worship == nil {
		return buildResult{}, errors.New("widgets: worship port unavailable")
	}
	sm, err := c.deps.Worship.Summary(c.date)
	if err != nil {
		return buildResult{}, err
	}
	data := WorshipData{
		Date: c.date, FarzDone: sm.FarzDone, FarzTotal: sm.FarzTotal,
		QazaRemaining: sm.QazaRemaining, HabitsDone: sm.HabitsDone, HabitsTotal: sm.HabitsTotal,
	}
	return buildResult{data: data, next: nextMidnight(c.now, c.loc)}, nil
}
