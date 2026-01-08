package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
)

var audioCmd = &cobra.Command{
	Use:   "audio <url>",
	Short: "Download audio as MP3",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		url := args[0]

		command := exec.Command(
			"yt-dlp",
			"-x",
			"--audio-format", "mp3",
			url,
		)

		command.Stdout = os.Stdout
		command.Stderr = os.Stderr

		err := command.Run()
		if err != nil {
			return fmt.Errorf("failed to download audio: %s", err.Error())
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(audioCmd)
}
