package domain

import "time"

type Activity struct {
	ID          string         `json:"id"`
	PipelineID string         `json:"pipeline_id"`
	ActorID     string         `json:"actor_id"`
	LogRecordID      string         `json:"logRecord_id,omitempty"`
	Kind        string         `json:"kind"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}

type AuditEvent struct {
	ID          string         `json:"id"`
	ActorID     string         `json:"actor_id"`
	PipelineID string         `json:"pipeline_id,omitempty"`
	Action      string         `json:"action"`
	TargetType  string         `json:"target_type"`
	TargetID    string         `json:"target_id"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	RequestID   string         `json:"request_id,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}

type Stats struct {
	Users         int            `json:"users"`
	Pipelines    int            `json:"active_pipelines"`
	Published     int            `json:"published_logRecords"`
	Comments      int            `json:"comments"`
	Recent30Days  map[string]int `json:"recent_30_days"`
	VisibleLogRecords  int            `json:"visible_logRecords"`
	PrivateHidden int            `json:"-"`
}
