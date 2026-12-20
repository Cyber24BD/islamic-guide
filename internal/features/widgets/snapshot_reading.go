package widgets

import (
	"errors"

	"islamic-guide/internal/kernel/ports"
)

// ReadingData is the data payload of the continue_reading widget kind.
type ReadingData struct {
	HasReading bool        `json:"hasReading"`
	Reading    *ports.Ayah `json:"reading,omitempty"`
}

func readingSpec() kindSpec {
	return kindSpec{
		info: KindInfo{
			ID:             "continue_reading",
			NameBn:         "পড়া চালিয়ে যান",
			DescriptionBn:  "কুরআন তিলাওয়াত যেখানে রেখেছেন সেখান থেকে এক নজরে।",
			DefaultOptions: map[string]any{},
			DefaultSize:    "S",
			Sizes:          Sizes,
		},
		build: buildReading,
	}
}

func buildReading(c *buildCtx) (buildResult, error) {
	if c.deps.Quran == nil {
		return buildResult{}, errors.New("widgets: quran port unavailable")
	}
	ayah, ok, err := c.deps.Quran.LastRead()
	if err != nil {
		return buildResult{}, err
	}
	data := ReadingData{HasReading: ok}
	if ok {
		a := ayah
		data.Reading = &a
	}
	return buildResult{data: data, next: nextMidnight(c.now, c.loc)}, nil
}
