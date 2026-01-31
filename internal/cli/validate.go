package cli

import (
	"fmt"
	"os"

	"github.com/nanthakumaran/watchtower/internal/engine"
	"github.com/spf13/cobra"
)

var validateCmd = &cobra.Command{
	Use:   "validate [rules_path]",
	Short: "Validate detection rules",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		rulesPath := args[0]
		rules, err := engine.LoadRules(rulesPath)
		if err != nil {
			fmt.Printf("Validation failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Successfully validated %d rules.\n", len(rules))
	},
}

func init() {
	rootCmd.AddCommand(validateCmd)
}
