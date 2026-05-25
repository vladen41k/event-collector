package entity

import "time"

type Event struct {
	EventID    string         `json:"event_id,omitempty"`
	EventType  string         `json:"event_type"`
	SessionID  string         `json:"session_id"`
	PageURL    string         `json:"page_url"`
	ElementID  string         `json:"element_id,omitempty"`
	Timestamp  time.Time      `json:"timestamp"`
	ReceivedAt time.Time      `json:"received_at"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}
