package ingest

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/nanthakumaran/watchtower/internal/domain"
)

func Normalize(raw []byte) (*domain.Event, error) {
	var rawMap map[string]interface{}
	if err := json.Unmarshal(raw, &rawMap); err != nil {
		return nil, fmt.Errorf("failed to parse json: %w", err)
	}

	evt := &domain.Event{
		Raw: raw,
	}

	if id, ok := rawMap["id"].(string); ok {
		evt.ID = id
	} else {
		evt.ID = uuid.New().String()
	}

	if tsStr, ok := rawMap["timestamp"].(string); ok {
		if ts, err := time.Parse(time.RFC3339, tsStr); err == nil {
			evt.Timestamp = ts
		} else {
			evt.Timestamp = time.Now()
		}
	} else {
		evt.Timestamp = time.Now()
	}

	if src, ok := rawMap["source"].(string); ok {
		evt.Source = src
	}
	if typ, ok := rawMap["type"].(string); ok {
		evt.Type = typ
	}
	if sev, ok := rawMap["severity"].(string); ok {
		evt.Severity = sev
	}
	if user, ok := rawMap["user"].(string); ok {
		evt.User = user
	} else if user, ok := rawMap["user_id"].(string); ok {
		evt.User = user
	}
	if ip, ok := rawMap["ip_address"].(string); ok {
		evt.IPAddress = ip
	} else if ip, ok := rawMap["src_ip"].(string); ok {
		evt.IPAddress = ip
	}

	evt.Metadata = rawMap

	if evt.Source == "" || evt.Type == "" {
		return nil, errors.New("missing required fields: source or type")
	}

	return evt, nil
}
