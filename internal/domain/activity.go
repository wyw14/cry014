package domain

import "time"

type Activity struct {
	ID          string         `json:"id"`
	ArchiveID string         `json:"archive_id"`
	ActorID     string         `json:"actor_id"`
	IllnessCaseID      string         `json:"illnessCase_id,omitempty"`
	Kind        string         `json:"kind"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}

type AuditEvent struct {
	ID          string         `json:"id"`
	ActorID     string         `json:"actor_id"`
	ArchiveID string         `json:"archive_id,omitempty"`
	Action      string         `json:"action"`
	TargetType  string         `json:"target_type"`
	TargetID    string         `json:"target_id"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	RequestID   string         `json:"request_id,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}

type Stats struct {
	Users         int            `json:"users"`
	Archives    int            `json:"active_archives"`
	Published     int            `json:"published_illnessCases"`
	Comments      int            `json:"comments"`
	Recent30Days  map[string]int `json:"recent_30_days"`
	VisibleIllnessCases  int            `json:"visible_illnessCases"`
	PrivateHidden int            `json:"-"`
}
