package cmd

import (
	"os"

	"github.com/itshirdeshk/yt-downloder/internal/config"
	"github.com/itshirdeshk/yt-downloder/internal/tui"
	"github.com/spf13/cobra"
)

var bitrate string

var audioCmd = &cobra.Command{
	Use:   "audio <url>",
	Short: "Download audio as MP3",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		url := args[0]

		// Load config
		cfg, _ := config.LoadConfig()

		// Override with flags if provided
		if themeFlag != "" {
			cfg.Theme = themeFlag
		}
		if output == "" && cfg.OutputDir != "" {
			output = cfg.OutputDir
		}
		if bitrate == "" {
			if cfg.DefaultBitrate != "" {
				bitrate = cfg.DefaultBitrate
			} else {
				bitrate = "192k"
			}
		}

		ytArgs := []string{
			"-x",
			"--audio-format", "mp3",
			"--audio-quality", bitrate,
			url,
		}

		if output != "" {
			ytArgs = append([]string{
				"-o", output + "/%(title)s.%(ext)s",
			}, ytArgs...)
		}

		_, err := tui.StartWithConfig(ytArgs, cfg)
		if err != nil {
			os.Exit(1)
		}
	},
}

func init() {
	audioCmd.Flags().StringVar(&bitrate, "bitrate", "192k", "Audio bitrate (128k, 192k, 320k)")
	audioCmd.Flags().StringVar(&output, "output", "", "Output directory")
	audioCmd.Flags().StringVar(&themeFlag, "theme", "", "Theme to use (neon, cyber, dark)")
	rootCmd.AddCommand(audioCmd)
}
