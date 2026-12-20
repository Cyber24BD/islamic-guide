package events

// Event names emitted from Go to the frontend (Wails events) and internal bus.
const (
	Changed         = "islamic-guide:changed"
	AIStreamDelta   = "ai:delta"
	AITool          = "ai:tool"
	AIApprovalReq   = "ai:approval-request"
	AIApprovalDone  = "ai:approval-resolved"
	AIDone          = "ai:done"
	ReminderFired   = "reminder:fired"
	BackupProgress  = "backup:progress"
	ContentProgress = "content:progress"
	WidgetsUpdated  = "widgets:updated"
	WidgetsSnapshot = "widgets:snapshot"
	ServerStatus    = "server:status"
	Back            = "islamic-guide:back"

	// QuranAudioProgress reports surah recitation download progress.
	QuranAudioProgress = "quran:audio-progress"
	// QuranTrackerUpdated reports khatm tracker changes (surah done, khatm done, settings).
	QuranTrackerUpdated = "quran:tracker-updated"
)

// AudioProgressPayload is the payload of quran:audio-progress.
type AudioProgressPayload struct {
	ReciterID string  `json:"reciterId"`
	SurahID   int     `json:"surahId"`
	Current   int64   `json:"current"`
	Total     int64   `json:"total"`
	Percent   float64 `json:"percent"`
	Done      bool    `json:"done"`
	Error     string  `json:"error,omitempty"`
}

// TrackerEventPayload is the payload of quran:tracker-updated.
type TrackerEventPayload struct {
	Mode            string `json:"mode,omitempty"`
	Action          string `json:"action"` // surah_finished | khatm_completed | settings_updated
	CycleID         int    `json:"cycleId,omitempty"`
	CompletedSurahs int    `json:"completedSurahs,omitempty"`
	KhatmCompleted  bool   `json:"khatmCompleted,omitempty"`
}

// ServerStatusPayload is the payload of server:status.
type ServerStatusPayload struct {
	Running bool   `json:"running"`
	Port    int    `json:"port"`
	URL     string `json:"url,omitempty"`
	Error   string `json:"error,omitempty"`
}

// ChangedPayload is the payload of islamic-guide:changed.
type ChangedPayload struct {
	Module string  `json:"module"`
	Action string  `json:"action"`
	IDs    []int64 `json:"ids,omitempty"`
}

// ReminderPayload is the payload of reminder:fired.
type ReminderPayload struct {
	Module   string `json:"module"`
	EntityID int64  `json:"entityId"`
	Title    string `json:"title"`
	Body     string `json:"body"`
	DueDate  string `json:"dueDate,omitempty"`
	DueTime  string `json:"dueTime,omitempty"`
}

// ProgressPayload is shared by backup:progress and content:progress.
type ProgressPayload struct {
	Operation string  `json:"operation"`
	Current   int     `json:"current"`
	Total     int     `json:"total"`
	Percent   float64 `json:"percent"`
	Message   string  `json:"message,omitempty"`
	Done      bool    `json:"done"`
	Error     string  `json:"error,omitempty"`
}
