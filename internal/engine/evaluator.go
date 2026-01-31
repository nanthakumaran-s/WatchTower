package engine

import (
	"strings"

	"github.com/nanthakumaran/watchtower/internal/domain"
)

type Engine struct {
	rules []domain.Rule
}

func NewEngine(rules []domain.Rule) *Engine {
	return &Engine{rules: rules}
}

func (e *Engine) Evaluate(evt *domain.Event) []domain.Rule {
	var matches []domain.Rule
	for _, rule := range e.rules {
		if evaluateCondition(rule.Conditions, evt) {
			matches = append(matches, rule)
		}
	}
	return matches
}

func evaluateCondition(cond domain.Condition, evt *domain.Event) bool {
	if len(cond.All) > 0 {
		for _, sub := range cond.All {
			if !evaluateCondition(sub, evt) {
				return false
			}
		}
		return true
	}

	if len(cond.Any) > 0 {
		for _, sub := range cond.Any {
			if evaluateCondition(sub, evt) {
				return true
			}
		}
		return false
	}

	return checkField(cond, evt)
}

func checkField(cond domain.Condition, evt *domain.Event) bool {
	val, ok := getField(evt, cond.Field)
	if !ok {
		return false
	}

	switch cond.Operator {
	case "eq":
		return val == cond.Value
	case "neq":
		return val != cond.Value
	case "contains":
		sVal, ok1 := val.(string)
		sCond, ok2 := cond.Value.(string)
		if ok1 && ok2 {
			return strings.Contains(sVal, sCond)
		}
	}
	return false
}

func getField(evt *domain.Event, field string) (interface{}, bool) {
	switch field {
	case "source":
		return evt.Source, true
	case "type":
		return evt.Type, true
	case "severity":
		return evt.Severity, true
	case "user":
		return evt.User, true
	case "ip_address":
		return evt.IPAddress, true
	}

	if val, ok := evt.Metadata[field]; ok {
		return val, true
	}
	return nil, false
}
