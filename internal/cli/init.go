package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/skydra/skydra/internal/config"
	"github.com/skydra/skydra/internal/ui"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a new Skydra project",
	Long:  "Set up deployment configuration for your full-stack project",
	RunE:  runInit,
}

func runInit(cmd *cobra.Command, args []string) error {
	ui.PrintHeader("Skydra Project Initialization")
	
	// Check if already initialized
	if _, err := os.Stat(".skydra"); err == nil {
		return fmt.Errorf("project already initialized (found .skydra directory)")
	}
	
	// Gather project configuration
	projectConfig, err := gatherProjectConfig()
	if err != nil {
		return fmt.Errorf("failed to gather project configuration: %w", err)
	}
	
	// Create .skydra directory
	if err := os.MkdirAll(".skydra", 0755); err != nil {
		return fmt.Errorf("failed to create .skydra directory: %w", err)
	}
	
	// Save configuration
	if err := config.SaveProjectConfig(projectConfig); err != nil {
		return fmt.Errorf("failed to save project configuration: %w", err)
	}
	
	ui.PrintSuccess("Project initialized successfully!")
	ui.PrintInfo("Configuration saved to .skydra/config.yaml")
	ui.PrintInfo("Next steps:")
	ui.PrintInfo("  1. Run 'skydra login' to authenticate with services")
	ui.PrintInfo("  2. Run 'skydra deploy' to deploy your project")
	
	return nil
}

func gatherProjectConfig() (*config.ProjectConfig, error) {
	cfg := &config.ProjectConfig{}
	
	// Project name
	projectName, err := ui.PromptString("Project name", filepath.Base(getCurrentDir()))
	if err != nil {
		return nil, err
	}
	cfg.Name = projectName
	
	// Frontend configuration
	frontendPath, err := ui.PromptString("Frontend path", "./frontend")
	if err != nil {
		return nil, err
	}
	cfg.Frontend.Path = frontendPath
	cfg.Frontend.Platform = "vercel" // Default for now
	
	// Backend configuration
	backendPath, err := ui.PromptString("Backend path", "./backend")
	if err != nil {
		return nil, err
	}
	cfg.Backend.Path = backendPath
	cfg.Backend.Platform = "aws" // Default for now
	
	backendPort, err := ui.PromptString("Backend port", "8080")
	if err != nil {
		return nil, err
	}
	cfg.Backend.Port = backendPort
	
	return cfg, nil
}

func getCurrentDir() string {
	dir, err := os.Getwd()
	if err != nil {
		return "my-project"
	}
	return dir
}