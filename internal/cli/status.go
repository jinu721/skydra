package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/skydra/skydra/internal/config"
	"github.com/skydra/skydra/internal/ui"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show deployment status",
	Long:  "Display current deployment information and service status",
	RunE:  runStatus,
}

func runStatus(cmd *cobra.Command, args []string) error {
	ui.PrintHeader("Deployment Status")
	
	// Load project configuration
	projectConfig, err := config.LoadProjectConfig()
	if err != nil {
		return fmt.Errorf("no project found. Run 'skydra init' first: %w", err)
	}
	
	ui.PrintInfo(fmt.Sprintf("Project: %s", projectConfig.Name))
	ui.PrintInfo(fmt.Sprintf("Frontend: %s (%s)", projectConfig.Frontend.Path, projectConfig.Frontend.Platform))
	ui.PrintInfo(fmt.Sprintf("Backend: %s (%s)", projectConfig.Backend.Path, projectConfig.Backend.Platform))
	
	// Load deployment info if available
	deploymentInfo, err := config.LoadDeploymentInfo()
	if err != nil {
		ui.PrintWarning("No deployment found. Run 'skydra deploy' to deploy")
		return nil
	}
	
	ui.PrintStep("Current Deployment:")
	ui.PrintInfo(fmt.Sprintf("Frontend URL: %s", deploymentInfo.FrontendURL))
	ui.PrintInfo(fmt.Sprintf("Backend URL:  %s", deploymentInfo.BackendURL))
	
	// TODO: Add health checks for deployed services
	
	return nil
}