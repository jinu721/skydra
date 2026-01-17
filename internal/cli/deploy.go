package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/skydra/skydra/internal/config"
	"github.com/skydra/skydra/internal/deployer"
	"github.com/skydra/skydra/internal/ui"
)

var deployCmd = &cobra.Command{
	Use:   "deploy",
	Short: "Deploy your project to production",
	Long:  "Build and deploy both frontend and backend to configured platforms",
	RunE:  runDeploy,
}

func runDeploy(cmd *cobra.Command, args []string) error {
	ui.PrintHeader("Deploying Project")
	
	// Load project configuration
	projectConfig, err := config.LoadProjectConfig()
	if err != nil {
		return fmt.Errorf("failed to load project configuration: %w", err)
	}
	
	// Load authentication configuration
	authConfig, err := config.LoadAuthConfig()
	if err != nil {
		return fmt.Errorf("authentication required. Run 'skydra login' first: %w", err)
	}
	
	// Create deployer
	d := deployer.New(projectConfig, authConfig)
	
	// Deploy backend first
	ui.PrintStep("Deploying backend...")
	backendURL, err := d.DeployBackend()
	if err != nil {
		return fmt.Errorf("backend deployment failed: %w", err)
	}
	ui.PrintSuccess(fmt.Sprintf("Backend deployed: %s", backendURL))
	
	// Deploy frontend with backend URL
	ui.PrintStep("Deploying frontend...")
	frontendURL, err := d.DeployFrontend(backendURL)
	if err != nil {
		return fmt.Errorf("frontend deployment failed: %w", err)
	}
	ui.PrintSuccess(fmt.Sprintf("Frontend deployed: %s", frontendURL))
	
	// Save deployment info
	deployment := &config.DeploymentInfo{
		FrontendURL: frontendURL,
		BackendURL:  backendURL,
	}
	
	if err := config.SaveDeploymentInfo(deployment); err != nil {
		ui.PrintWarning("Failed to save deployment info")
	}
	
	ui.PrintHeader("Deployment Complete!")
	ui.PrintInfo(fmt.Sprintf("Frontend: %s", frontendURL))
	ui.PrintInfo(fmt.Sprintf("Backend:  %s", backendURL))
	
	return nil
}