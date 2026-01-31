package cli

import (
	"bufio"
	"fmt"
	"os"

	"github.com/nanthakumaran/watchtower/internal/alert"
	"github.com/nanthakumaran/watchtower/internal/domain"
	"github.com/nanthakumaran/watchtower/internal/engine"
	"github.com/nanthakumaran/watchtower/internal/ingest"
	"github.com/nanthakumaran/watchtower/internal/store"
	"github.com/spf13/cobra"
)

var inputRulesPath string

var ingestCmd = &cobra.Command{
	Use:   "ingest [event_file]",
	Short: "Ingest security events from a file",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		eventFile := args[0]

		rules, err := engine.LoadRules(inputRulesPath)
		if err != nil {
			fmt.Printf("Failed to load rules: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Loaded %d rules.\n", len(rules))

		eng := engine.NewEngine(rules)

		alertStore, err := store.NewAlertStore("alerts.db")
		if err != nil {
			fmt.Printf("Failed to open alert store: %v\n", err)
			os.Exit(1)
		}
		defer alertStore.Close()

		file, err := os.Open(eventFile)
		if err != nil {
			fmt.Printf("Failed to open event file: %v\n", err)
			os.Exit(1)
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		processed := 0
		alertsCount := 0

		for scanner.Scan() {
			raw := scanner.Bytes()
			evt, err := ingest.Normalize(raw)
			if err != nil {
				fmt.Printf("Skipping invalid event: %v\n", err)
				continue
			}

			matchedRules := eng.Evaluate(evt)
			for _, rule := range matchedRules {
				al := alert.Generate(rule, []domain.Event{*evt})
				if err := alertStore.Save(al); err != nil {
					fmt.Printf("Failed to save alert: %v\n", err)
				} else {
					alertsCount++
				}
			}
			processed++
		}

		if err := scanner.Err(); err != nil {
			fmt.Printf("Error reading file: %v\n", err)
		}

		fmt.Printf("Processed %d events. Generated %d alerts.\n", processed, alertsCount)
	},
}

func init() {
	ingestCmd.Flags().StringVarP(&inputRulesPath, "rules", "r", "rules/", "Path to rules directory")
	rootCmd.AddCommand(ingestCmd)
}
