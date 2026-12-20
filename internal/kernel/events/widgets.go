package events

// WidgetsUpdatedPayload is emitted after a widget instance snapshot is rebuilt
// or the instance itself is removed.
type WidgetsUpdatedPayload struct {
	InstanceID string `json:"instanceId"`
	Kind       string `json:"kind"`
	Removed    bool   `json:"removed,omitempty"`
}

// WidgetsSnapshotPayload pushes the full snapshot to live widget surfaces.
type WidgetsSnapshotPayload struct {
	InstanceID string `json:"instanceId"`
	Snapshot   any    `json:"snapshot"`
}
