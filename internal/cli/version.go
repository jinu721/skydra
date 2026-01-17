package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

const Version = "0.1.0"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("Skydra v%s\n", Version)
		fmt.Println("CLI-first deployment orchestration tool")
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}