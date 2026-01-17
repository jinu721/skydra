package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/skydra/skydra/internal/auth"
	"github.com/skydra/skydra/internal/config"
	"github.com/skydra/skydra/internal/ui"
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Authenticate with GitHub, Vercel, and AWS",
	Long:  "Set up authentication tokens for deployment platforms",
	RunE:  runLogin,
}

func runLogin(cmd *cobra.Command, args []string) error {
	ui.PrintHeader("Skydra Authentication")
	
	authConfig := &config.AuthConfig{}
	
	// GitHub OAuth
	ui.PrintStep("Authenticating with GitHub...")
	githubToken, err := auth.AuthenticateGitHub()
	if err != nil {
		return fmt.Errorf("GitHub authentication failed: %w", err)
	}
	authConfig.GitHub.Token = githubToken
	ui.PrintSuccess("GitHub authentication successful")
	
	// Vercel OAuth
	ui.PrintStep("Authenticating with Vercel...")
	vercelToken, err := auth.AuthenticateVercel()
	if err != nil {
		return fmt.Errorf("Vercel authentication failed: %w", err)
	}
	authConfig.Vercel.Token = vercelToken
	ui.PrintSuccess("Vercel authentication successful")
	
	// AWS Credentials
	ui.PrintStep("Setting up AWS credentials...")
	awsConfig, err := auth.SetupAWS()
	if err != nil {
		return fmt.Errorf("AWS setup failed: %w", err)
	}
	authConfig.AWS = *awsConfig
	ui.PrintSuccess("AWS credentials configured")
	
	// Save authentication configuration
	if err := config.SaveAuthConfig(authConfig); err != nil {
		return fmt.Errorf("failed to save authentication configuration: %w", err)
	}
	
	ui.PrintSuccess("All services authenticated successfully!")
	ui.PrintInfo("You can now run 'skydra deploy' to deploy your project")
	
	return nil
}