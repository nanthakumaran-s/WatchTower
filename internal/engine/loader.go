package engine

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/nanthakumaran/watchtower/internal/domain"
	"gopkg.in/yaml.v3"
)

func LoadRules(path string) ([]domain.Rule, error) {
	var rules []domain.Rule
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	if !info.IsDir() {
		return loadRuleFile(path)
	}

	err = filepath.Walk(path, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && (filepath.Ext(path) == ".yaml" || filepath.Ext(path) == ".yml") {
			loaded, err := loadRuleFile(path)
			if err != nil {
				return err
			}
			rules = append(rules, loaded...)
		}
		return nil
	})

	return rules, err
}

func loadRuleFile(path string) ([]domain.Rule, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read rule file %s: %w", path, err)
	}

	var rule domain.Rule
	if err := yaml.Unmarshal(data, &rule); err != nil {
		return nil, fmt.Errorf("failed to parse rule file %s: %w", path, err)
	}

	if rule.ID == "" {
		return nil, fmt.Errorf("rule in %s missing ID", path)
	}

	return []domain.Rule{rule}, nil
}
