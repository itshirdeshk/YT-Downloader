package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
)

var videoCmd = &cobra.Command{
	Use:   "video <url>",
	Short: "Download YouTube video",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		url := args[0]

		command := exec.Command("yt-dlp", url)
		command.Stdout = os.Stdout
		command.Stderr = os.Stderr

		err := command.Run()
		if err != nil {
			return fmt.Errorf("failed to download video: %s", err.Error())
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(videoCmd)
}
