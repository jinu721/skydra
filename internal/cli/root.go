package cli

import (
	"github.com/spf13/cobra"
	"github.com/skydra/skydra/internal/config"
)

var rootCmd = &cobra.Command{
	Use:   "skydra",
	Short: "CLI-first deployment orchestration tool",
	Long: `Skydra automates production deployment for full-stack projects
by running on top of GitHub, Vercel, and AWS. Deploy with one command,
no cloud dashboards required.`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	cobra.OnInitialize(config.InitConfig)
	
	// Add subcommands
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(deployCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(logsCmd)
	rootCmd.AddCommand(destroyCmd)
	rootCmd.AddCommand(loginCmd)
	rootCmd.AddCommand(envCmd)
}