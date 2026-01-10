package cmd

import (
	"fmt"

	"github.com/itshirdeshk/yt-downloder/internal/config"
	"github.com/itshirdeshk/yt-downloder/internal/engine"
	"github.com/itshirdeshk/yt-downloder/internal/tui"
	"github.com/spf13/cobra"
)

var queueCmd = &cobra.Command{
	Use:   "queue [urls...]",
	Short: "Download multiple videos in queue",
	Long:  `Download multiple YouTube videos sequentially or concurrently based on configuration`,
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		cfg, _ := config.LoadConfig()

		// Create queue
		queue := &engine.Queue{}

		// Add all URLs to queue
		for _, url := range args {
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

			queue.Add(engine.Job{Args: ytArgs})
		}

		fmt.Printf("📋 Queued %d downloads\n", len(args))

		// Process queue
		completed := 0
		failed := 0

		for i := 0; i < len(args); i++ {
			job := queue.Next()
			if job == nil {
				break
			}

			fmt.Printf("\n⏳ Processing %d/%d\n", i+1, len(args))

			_, err := tui.StartWithConfig(job.Args, cfg)
			if err != nil {
				fmt.Printf("❌ Failed: %v\n", err)
				failed++
				continue
			}
			completed++
		}

		fmt.Printf("\n✅ Queue complete! Success: %d, Failed: %d\n", completed, failed)
	},
}

func init() {
	queueCmd.Flags().StringVar(&quality, "quality", "", "Video quality (360p, 480p, 720p, 1080p)")
	queueCmd.Flags().StringVar(&output, "output", "", "Output directory")
	rootCmd.AddCommand(queueCmd)
}
