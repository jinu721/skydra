package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/skydra/skydra/internal/config"
	"github.com/skydra/skydra/internal/deployer"
	"github.com/skydra/skydra/internal/ui"
)

var destroyCmd = &cobra.Command{
	Use:   "destroy",
	Short: "Destroy deployment and clean up resources",
	Long:  "Remove all deployed resources from cloud platforms",
	RunE:  runDestroy,
}

var force bool

func init() {
	destroyCmd.Flags().BoolVarP(&force, "force", "f", false, "Skip confirmation prompt")
}

func runDestroy(cmd *cobra.Command, args []string) error {
	ui.PrintHeader("Destroy Deployment")
	
	// Load configurations
	projectConfig, err := config.LoadProjectConfig()
	if err != nil {
		return fmt.Errorf("no project found: %w", err)
	}
	
	authConfig, err := config.LoadAuthConfig()
	if err != nil {
		return fmt.Errorf("authentication required: %w", err)
	}
	
	// Confirmation
	if !force {
		confirmed, err := ui.PromptConfirm(fmt.Sprintf("Are you sure you want to destroy the deployment for '%s'?", projectConfig.Name))
		if err != nil {
			return err
		}
		if !confirmed {
			ui.PrintInfo("Destroy cancelled")
			return nil
		}
	}
	
	// Create deployer
	d := deployer.New(projectConfig, authConfig)
	
	// Destroy resources
	ui.PrintStep("Destroying backend resources...")
	if err := d.DestroyBackend(); err != nil {
		ui.PrintWarning(fmt.Sprintf("Failed to destroy backend: %v", err))
	} else {
		ui.PrintSuccess("Backend resources destroyed")
	}
	
	ui.PrintStep("Destroying frontend resources...")
	if err := d.DestroyFrontend(); err != nil {
		ui.PrintWarning(fmt.Sprintf("Failed to destroy frontend: %v", err))
	} else {
		ui.PrintSuccess("Frontend resources destroyed")
	}
	
	// Clean up local deployment info
	if err := config.RemoveDeploymentInfo(); err != nil {
		ui.PrintWarning("Failed to clean up local deployment info")
	}
	
	ui.PrintSuccess("Deployment destroyed successfully!")
	
	return nil
}