package domain

import "time"

type Rule struct {
	ID          string        `yaml:"id"`
	Version     string        `yaml:"version"`
	Name        string        `yaml:"name"`
	Description string        `yaml:"description"`
	Severity    string        `yaml:"severity"`
	Conditions  Condition     `yaml:"conditions"`
	Window      time.Duration `yaml:"window"`
	Threshold   int           `yaml:"threshold"`
}

type Condition struct {
	Field    string      `yaml:"field"`
	Operator string      `yaml:"operator"`
	Value    interface{} `yaml:"value"`
	All      []Condition `yaml:"all,omitempty"`
	Any      []Condition `yaml:"any,omitempty"`
}
