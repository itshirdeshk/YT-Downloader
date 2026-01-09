package cmd

import (
	"os"

	"github.com/itshirdeshk/yt-downloder/internal/config"
	"github.com/itshirdeshk/yt-downloder/internal/tui"
	"github.com/spf13/cobra"
)

var quality string
var output string
var themeFlag string

var videoCmd = &cobra.Command{
	Use:   "video <url>",
	Short: "Download YouTube video",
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
		if quality == "" && cfg.DefaultQuality != "" {
			quality = cfg.DefaultQuality
		}

		format := "bestvideo+bestaudio/best"
		if quality != "" {
			format = "bestvideo[height<=" + quality[:len(quality)-1] + "]+bestaudio/best"
		}

		ytArgs := []string{
			"-f", format,
			url,
		}

		if output != "" {
			ytArgs = append([]string{
				"-o", output + "/%(title)s.%(ext)s",
			}, ytArgs...)
		}

		err := tui.StartWithConfig(ytArgs, cfg)
		if err != nil {
			os.Exit(1)
		}
	},
}

func init() {
	videoCmd.Flags().StringVar(&quality, "quality", "", "Video quality (360p, 480p, 720p, 1080p)")
	videoCmd.Flags().StringVar(&output, "output", "", "Output directory")
	videoCmd.Flags().StringVar(&themeFlag, "theme", "", "Theme to use (neon, cyber, dark)")
	rootCmd.AddCommand(videoCmd)
}
