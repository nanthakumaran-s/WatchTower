package domain

import (
	"encoding/json"
	"time"
)

type Event struct {
	ID        string                 `json:"id"`
	Timestamp time.Time              `json:"timestamp"`
	Source    string                 `json:"source"`
	Type      string                 `json:"type"`
	Severity  string                 `json:"severity"`
	User      string                 `json:"user,omitempty"`
	IPAddress string                 `json:"ip_address,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	Raw       json.RawMessage        `json:"raw,omitempty"`
}
