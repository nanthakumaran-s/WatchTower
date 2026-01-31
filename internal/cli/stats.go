package cli

import (
	"fmt"
	"os"

	"github.com/nanthakumaran/watchtower/internal/store"
	"github.com/spf13/cobra"
)

var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show system statistics",
	Run: func(cmd *cobra.Command, args []string) {
		alertStore, err := store.NewAlertStore("alerts.db")
		if err != nil {
			fmt.Printf("Failed to open alert store: %v\n", err)
			os.Exit(1)
		}
		defer alertStore.Close()

		alerts, err := alertStore.List()
		if err != nil {
			fmt.Printf("Failed to list alerts: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Total Alerts Generated: %d\n", len(alerts))
	},
}

func init() {
	rootCmd.AddCommand(statsCmd)
}
