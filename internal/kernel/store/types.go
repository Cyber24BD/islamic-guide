package store

import "time"

// Migration is one append-only, module-owned SQL migration.
type Migration struct {
	Module  string
	Version int
	Name    string
	SQL     string
}

// AuditRow mirrors a row of audit_log.
type AuditRow struct {
	ID         int64   `json:"id"`
	Actor      string  `json:"actor"`
	SessionID  int64   `json:"sessionId"`
	ToolName   string  `json:"toolName"`
	Module     string  `json:"module"`
	Kind       string  `json:"kind"`
	EntityID   int64   `json:"entityId"`
	ArgsJSON   string  `json:"argsJson"`
	BeforeJSON *string `json:"beforeJson"`
	AfterJSON  *string `json:"afterJson"`
	Status     string  `json:"status"`
	Error      string  `json:"error"`
	CreatedAt  string  `json:"createdAt"`
	UndoneAt   *string `json:"undoneAt"`
}

// Attachment describes metadata for a file stored under <dataDir>/attachments/<module>/.
type Attachment struct {
	ID        int64  `json:"id"`
	Module    string `json:"module"`
	OwnerID   int64  `json:"ownerId"`
	FileName  string `json:"fileName"`
	Mime      string `json:"mime"`
	Size      int64  `json:"size"`
	SHA256    string `json:"sha256"`
	Path      string `json:"path"`
	CreatedAt string `json:"createdAt"`
}

// MigrationResult summarizes applied migrations.
type MigrationResult struct {
	Applied []string `json:"applied"`
	Skipped int      `json:"skipped"`
}

func nowUTC() string { return time.Now().UTC().Format(time.RFC3339Nano) }
