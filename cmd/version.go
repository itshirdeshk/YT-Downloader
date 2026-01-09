package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var Version = "1.0.0"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Give version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("ytdl version:", Version)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
