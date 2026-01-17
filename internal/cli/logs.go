package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/skydra/skydra/internal/config"
	"github.com/skydra/skydra/internal/logs"
	"github.com/skydra/skydra/internal/ui"
)

var logsCmd = &cobra.Command{
	Use:   "logs",
	Short: "View deployment logs",
	Long:  "Stream logs from backend and frontend deployments",
	RunE:  runLogs,
}

var (
	follow   bool
	service  string
	lines    int
)

func init() {
	logsCmd.Flags().BoolVarP(&follow, "follow", "f", false, "Follow log output")
	logsCmd.Flags().StringVarP(&service, "service", "s", "", "Service to show logs for (frontend|backend)")
	logsCmd.Flags().IntVarP(&lines, "lines", "n", 100, "Number of lines to show")
}

func runLogs(cmd *cobra.Command, args []string) error {
	ui.PrintHeader("Deployment Logs")
	
	// Load configurations
	projectConfig, err := config.LoadProjectConfig()
	if err != nil {
		return fmt.Errorf("no project found. Run 'skydra init' first: %w", err)
	}
	
	authConfig, err := config.LoadAuthConfig()
	if err != nil {
		return fmt.Errorf("authentication required. Run 'skydra login' first: %w", err)
	}
	
	// Create logs client
	logsClient := logs.New(projectConfig, authConfig)
	
	switch service {
	case "frontend":
		return logsClient.StreamFrontendLogs(follow, lines)
	case "backend":
		return logsClient.StreamBackendLogs(follow, lines)
	case "":
		// Show both
		ui.PrintStep("Backend Logs:")
		if err := logsClient.StreamBackendLogs(false, lines/2); err != nil {
			ui.PrintWarning(fmt.Sprintf("Failed to get backend logs: %v", err))
		}
		
		ui.PrintStep("Frontend Logs:")
		return logsClient.StreamFrontendLogs(follow, lines/2)
	default:
		return fmt.Errorf("unknown service: %s. Use 'frontend' or 'backend'", service)
	}
}