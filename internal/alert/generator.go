package alert

import (
	"time"

	"github.com/google/uuid"
	"github.com/nanthakumaran/watchtower/internal/domain"
)

func Generate(rule domain.Rule, events []domain.Event) domain.Alert {
	return domain.Alert{
		ID:          uuid.New().String(),
		RuleID:      rule.ID,
		RuleVersion: rule.Version,
		Severity:    rule.Severity,
		Timestamp:   time.Now(),
		Events:      events,
		Description: rule.Description,
	}
}
