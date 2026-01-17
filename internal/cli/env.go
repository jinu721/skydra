package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/skydra/skydra/internal/config"
	"github.com/skydra/skydra/internal/env"
	"github.com/skydra/skydra/internal/ui"
)

var envCmd = &cobra.Command{
	Use:   "env",
	Short: "Manage environment variables",
	Long:  "Add, remove, and sync environment variables across platforms",
}

var envSetCmd = &cobra.Command{
	Use:   "set KEY=VALUE",
	Short: "Set an environment variable",
	Args:  cobra.ExactArgs(1),
	RunE:  runEnvSet,
}

var envListCmd = &cobra.Command{
	Use:   "list",
	Short: "List environment variables",
	RunE:  runEnvList,
}

var envRemoveCmd = &cobra.Command{
	Use:   "remove KEY",
	Short: "Remove an environment variable",
	Args:  cobra.ExactArgs(1),
	RunE:  runEnvRemove,
}

var envSyncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Sync environment variables to all platforms",
	RunE:  runEnvSync,
}

func init() {
	envCmd.AddCommand(envSetCmd)
	envCmd.AddCommand(envListCmd)
	envCmd.AddCommand(envRemoveCmd)
	envCmd.AddCommand(envSyncCmd)
}

func runEnvSet(cmd *cobra.Command, args []string) error {
	// Parse KEY=VALUE
	key, value, err := env.ParseKeyValue(args[0])
	if err != nil {
		return fmt.Errorf("invalid format. Use KEY=VALUE: %w", err)
	}
	
	// Load configurations
	projectConfig, err := config.LoadProjectConfig()
	if err != nil {
		return fmt.Errorf("no project found: %w", err)
	}
	
	authConfig, err := config.LoadAuthConfig()
	if err != nil {
		return fmt.Errorf("authentication required: %w", err)
	}
	
	// Create env manager
	envManager := env.New(projectConfig, authConfig)
	
	// Set environment variable
	if err := envManager.Set(key, value); err != nil {
		return fmt.Errorf("failed to set environment variable: %w", err)
	}
	
	ui.PrintSuccess(fmt.Sprintf("Environment variable '%s' set successfully", key))
	ui.PrintInfo("Run 'skydra env sync' to sync to all platforms")
	
	return nil
}

func runEnvList(cmd *cobra.Command, args []string) error {
	projectConfig, err := config.LoadProjectConfig()
	if err != nil {
		return fmt.Errorf("no project found: %w", err)
	}
	
	envVars, err := config.LoadEnvVars()
	if err != nil {
		ui.PrintInfo("No environment variables found")
		return nil
	}
	
	ui.PrintHeader(fmt.Sprintf("Environment Variables (%s)", projectConfig.Name))
	
	for key, value := range envVars {
		// Mask sensitive values
		maskedValue := env.MaskValue(value)
		ui.PrintInfo(fmt.Sprintf("%s=%s", key, maskedValue))
	}
	
	return nil
}

func runEnvRemove(cmd *cobra.Command, args []string) error {
	key := args[0]
	
	// Load configurations
	projectConfig, err := config.LoadProjectConfig()
	if err != nil {
		return fmt.Errorf("no project found: %w", err)
	}
	
	authConfig, err := config.LoadAuthConfig()
	if err != nil {
		return fmt.Errorf("authentication required: %w", err)
	}
	
	// Create env manager
	envManager := env.New(projectConfig, authConfig)
	
	// Remove environment variable
	if err := envManager.Remove(key); err != nil {
		return fmt.Errorf("failed to remove environment variable: %w", err)
	}
	
	ui.PrintSuccess(fmt.Sprintf("Environment variable '%s' removed successfully", key))
	ui.PrintInfo("Run 'skydra env sync' to sync to all platforms")
	
	return nil
}

func runEnvSync(cmd *cobra.Command, args []string) error {
	ui.PrintHeader("Syncing Environment Variables")
	
	// Load configurations
	projectConfig, err := config.LoadProjectConfig()
	if err != nil {
		return fmt.Errorf("no project found: %w", err)
	}
	
	authConfig, err := config.LoadAuthConfig()
	if err != nil {
		return fmt.Errorf("authentication required: %w", err)
	}
	
	// Create env manager
	envManager := env.New(projectConfig, authConfig)
	
	// Sync to all platforms
	ui.PrintStep("Syncing to GitHub...")
	if err := envManager.SyncToGitHub(); err != nil {
		return fmt.Errorf("failed to sync to GitHub: %w", err)
	}
	ui.PrintSuccess("GitHub secrets updated")
	
	ui.PrintStep("Syncing to Vercel...")
	if err := envManager.SyncToVercel(); err != nil {
		return fmt.Errorf("failed to sync to Vercel: %w", err)
	}
	ui.PrintSuccess("Vercel environment variables updated")
	
	ui.PrintStep("Syncing to AWS...")
	if err := envManager.SyncToAWS(); err != nil {
		return fmt.Errorf("failed to sync to AWS: %w", err)
	}
	ui.PrintSuccess("AWS environment variables updated")
	
	ui.PrintSuccess("Environment variables synced to all platforms!")
	
	return nil
}