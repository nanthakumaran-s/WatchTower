package cli

import (
	"fmt"
	"os"
	"time"

	"github.com/nanthakumaran/watchtower/internal/store"
	"github.com/spf13/cobra"
)

var alertsCmd = &cobra.Command{
	Use:   "alerts",
	Short: "Manage and view alerts",
}

var listAlertsCmd = &cobra.Command{
	Use:   "list",
	Short: "List all generated alerts",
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

		fmt.Printf("Found %d alerts:\n", len(alerts))
		for _, a := range alerts {
			fmt.Printf("[%s] [%s] %s - %s\n", a.Timestamp.Format(time.RFC3339), a.Severity, a.RuleID, a.Description)
		}
	},
}

func init() {
	alertsCmd.AddCommand(listAlertsCmd)
	rootCmd.AddCommand(alertsCmd)
}
