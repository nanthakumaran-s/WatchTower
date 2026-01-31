package domain

import "time"

type Alert struct {
	ID          string    `json:"id"`
	RuleID      string    `json:"rule_id"`
	RuleVersion string    `json:"rule_version"`
	Severity    string    `json:"severity"`
	Timestamp   time.Time `json:"timestamp"`
	Events      []Event   `json:"events"`
	Description string    `json:"description"`
}
