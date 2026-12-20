package ports

// TasbihSession is the active counting session view used by widgets.
type TasbihSession struct {
	PresetID  int64  `json:"presetId"`
	DhikrName string `json:"dhikrName"`
	Count     int    `json:"count"`
	Target    int    `json:"target"`
}

// TasbihOverview is the compact tasbih state used by aggregate surfaces.
type TasbihOverview struct {
	Active     *TasbihSession `json:"active,omitempty"`
	TodayCount int            `json:"todayCount"`
	TotalCount int            `json:"totalCount"`
}

// Tasbih exposes the read-only counter overview for Home and widgets.
type Tasbih interface {
	Overview() (TasbihOverview, error)
}
