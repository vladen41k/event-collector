package entity

type Event struct {
	EventID    string         `json:"event_id,omitempty"`
	EventType  string         `json:"event_type"`
	SessionID  string         `json:"session_id"`
	PageURL    string         `json:"page_url"`
	ElementID  string         `json:"element_id,omitempty"`
	Timestamp  string         `json:"timestamp"`
	ReceivedAt string         `json:"received_at"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}
