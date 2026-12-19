package events

// AIDeltaPayload is emitted for each streamed assistant text fragment.
type AIDeltaPayload struct {
	SessionID int64  `json:"sessionId"`
	Delta     string `json:"delta"`
}

// AIToolPayload is emitted when a tool call starts or finishes.
type AIToolPayload struct {
	SessionID int64          `json:"sessionId"`
	ToolName  string         `json:"toolName"`
	Kind      string         `json:"kind"`
	Status    string         `json:"status"`
	Args      map[string]any `json:"args,omitempty"`
	Result    any            `json:"result,omitempty"`
	Error     string         `json:"error,omitempty"`
	AuditID   int64          `json:"auditId,omitempty"`
}

// AIApprovalPayload is emitted when a write/delete tool needs user approval.
type AIApprovalPayload struct {
	ID        string         `json:"id"`
	SessionID int64          `json:"sessionId"`
	ToolName  string         `json:"toolName"`
	Kind      string         `json:"kind"`
	Title     string         `json:"title"`
	Summary   string         `json:"summary"`
	Args      map[string]any `json:"args,omitempty"`
}

// AIApprovalResolvedPayload is emitted when an approval request is resolved.
type AIApprovalResolvedPayload struct {
	ID        string `json:"id"`
	SessionID int64  `json:"sessionId"`
	Approved  bool   `json:"approved"`
}

// AICitation is one source reference attached to an assistant reply.
type AICitation struct {
	Kind      string         `json:"kind"`
	Title     string         `json:"title"`
	Reference string         `json:"reference"`
	Snippet   string         `json:"snippet,omitempty"`
	Route     string         `json:"route,omitempty"`
	Params    map[string]any `json:"params,omitempty"`
}

// AIDonePayload is emitted when a chat run completes, is cancelled or fails.
type AIDonePayload struct {
	SessionID int64        `json:"sessionId"`
	MessageID int64        `json:"messageId,omitempty"`
	Content   string       `json:"content,omitempty"`
	Citations []AICitation `json:"citations,omitempty"`
	Status    string       `json:"status"`
	Error     string       `json:"error,omitempty"`
}
