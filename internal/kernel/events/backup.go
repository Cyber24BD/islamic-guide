package events

// BackupProgressPayload is emitted while a backup or restore runs.
type BackupProgressPayload struct {
	RunID   int64  `json:"runId"`
	Stage   string `json:"stage"`
	Percent int    `json:"percent"`
	Message string `json:"message,omitempty"`
}
