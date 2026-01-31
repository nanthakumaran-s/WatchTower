package cli

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "watchtower",
	Short: "WatchTower is a CLI-driven Detection-as-Code platform",
	Long:  `WatchTower ingests security events, normalizes them, and matches them against versioned detection rules.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
