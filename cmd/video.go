package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/itshirdeshk/yt-downloder/internal/config"
	"github.com/itshirdeshk/yt-downloder/internal/tui"
	"github.com/spf13/cobra"
)

var quality string
var output string
var themeFlag string
var playVideo bool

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

		downloadedFile, err := tui.StartWithConfig(ytArgs, cfg)
		if err != nil {
			os.Exit(1)
		}

		// If file path wasn't captured or doesn't exist, find it by video ID
		if playVideo {
			if downloadedFile == "" || !fileExists(downloadedFile) {
				fmt.Println("\n🔍 Locating downloaded file...")
				videoID := extractVideoID(url)
				downloadedFile = findDownloadedFile(videoID, output)
				if downloadedFile != "" {
					fmt.Printf("✅ Found: %s\n", filepath.Base(downloadedFile))
				}
			}

			// Debug: Print downloaded file path
			fmt.Printf("\n[DEBUG] Downloaded file: '%s'\n", downloadedFile)
			fmt.Printf("[DEBUG] File exists: %v\n", fileExists(downloadedFile))
		}

		// Play video in ASCII if requested and download succeeded
		if playVideo && downloadedFile != "" && fileExists(downloadedFile) {
			fmt.Println("\n🎬 Starting ASCII video player...")
			theme := tui.GetTheme(cfg.Theme)
			if err := tui.PlayVideo(downloadedFile, theme); err != nil {
				fmt.Printf("❌ Playback error: %v\n", err)
			}
		} else if playVideo {
			fmt.Println("\n⚠️  Could not find downloaded file. Video playback skipped.")
		}
	},
}

// extractVideoID extracts the YouTube video ID from a URL
func extractVideoID(url string) string {
	// Pattern: v=XXXXXXXXXXX or youtu.be/XXXXXXXXXXX
	re := regexp.MustCompile(`(?:v=|youtu\.be/)([a-zA-Z0-9_-]{11})`)
	matches := re.FindStringSubmatch(url)
	if len(matches) >= 2 {
		return matches[1]
	}
	return ""
}

// findDownloadedFile finds a video file containing the video ID
func findDownloadedFile(videoID, outputDir string) string {
	if videoID == "" {
		return ""
	}

	searchDir := "."
	if outputDir != "" {
		searchDir = outputDir
	}

	// Look for files containing the video ID
	pattern := fmt.Sprintf("*[%s]*", videoID)
	matches, err := filepath.Glob(filepath.Join(searchDir, pattern))
	if err != nil || len(matches) == 0 {
		return ""
	}

	// Find the most recently modified video file
	var newestFile string
	var newestTime time.Time

	for _, match := range matches {
		// Check if it's a video file
		ext := strings.ToLower(filepath.Ext(match))
		if ext == ".mp4" || ext == ".webm" || ext == ".mkv" || ext == ".avi" {
			info, err := os.Stat(match)
			if err == nil {
				if newestFile == "" || info.ModTime().After(newestTime) {
					newestFile = match
					newestTime = info.ModTime()
				}
			}
		}
	}

	return newestFile
}

// fileExists checks if a file exists
func fileExists(path string) bool {
	if path == "" {
		return false
	}
	_, err := os.Stat(path)
	return err == nil
}

// getDownloadedFilePath tries to get the output filename using yt-dlp
func getDownloadedFilePath(url, outputDir string) string {
	args := []string{"--get-filename", "-o"}

	if outputDir != "" {
		args = append(args, outputDir+"/%(title)s.%(ext)s")
	} else {
		args = append(args, "%(title)s.%(ext)s")
	}

	args = append(args, url)

	cmd := exec.Command("yt-dlp", args...)
	output, err := cmd.Output()
	if err != nil {
		return ""
	}

	return strings.TrimSpace(string(output))
}

func init() {
	videoCmd.Flags().StringVar(&quality, "quality", "", "Video quality (360p, 480p, 720p, 1080p)")
	videoCmd.Flags().StringVar(&output, "output", "", "Output directory")
	videoCmd.Flags().StringVar(&themeFlag, "theme", "", "Theme to use (neon, cyber, dark)")
	videoCmd.Flags().BoolVar(&playVideo, "play", false, "Play video in ASCII art after download")
	rootCmd.AddCommand(videoCmd)
}
