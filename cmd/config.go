package cmd

import (
	"fmt"
	"os"

	"github.com/itshirdeshk/yt-downloder/internal/config"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage ytdl configuration",
}

var configInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Create default configuration file",
	Run: func(cmd *cobra.Command, args []string) {
		if err := config.CreateDefaultConfig(); err != nil {
			fmt.Printf("❌ Failed to create config: %v\n", err)
			os.Exit(1)
		}

		path, _ := config.GetConfigPath()
		fmt.Printf("✅ Created default config at: %s\n", path)
		fmt.Println("\nYou can now edit this file to customize your experience:")
		fmt.Println("  - Theme: neon, cyber, dark")
		fmt.Println("  - Logo: neon, cyber, minimal, retro, block, random")
		fmt.Println("  - Enable/disable features like progress, confetti, animations")
	},
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show current configuration",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.LoadConfig()
		if err != nil {
			fmt.Printf("❌ Failed to load config: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("📝 Current Configuration:")
		fmt.Printf("  Theme:            %s\n", cfg.Theme)
		fmt.Printf("  Logo:             %s\n", cfg.Logo)
		fmt.Printf("  Show Progress:    %v\n", cfg.ShowProgress)
		fmt.Printf("  Show Confetti:    %v\n", cfg.ShowConfetti)
		fmt.Printf("  Max Log Lines:    %d\n", cfg.MaxLogLines)
		fmt.Printf("  Animate Success:  %v\n", cfg.AnimateSuccess)
		fmt.Printf("  Color Messages:   %v\n", cfg.ColorMessages)
		fmt.Printf("  Output Dir:       %s\n", cfg.OutputDir)
		fmt.Printf("  Default Quality:  %s\n", cfg.DefaultQuality)
		fmt.Printf("  Default Bitrate:  %s\n", cfg.DefaultBitrate)
		fmt.Printf("  Enable Queue:     %v\n", cfg.EnableQueue)
		fmt.Printf("  Max Concurrent:   %d\n", cfg.MaxConcurrent)

		path, _ := config.GetConfigPath()
		fmt.Printf("\n📁 Config file: %s\n", path)
	},
}

var configPathCmd = &cobra.Command{
	Use:   "path",
	Short: "Show configuration file path",
	Run: func(cmd *cobra.Command, args []string) {
		path, err := config.GetConfigPath()
		if err != nil {
			fmt.Printf("❌ Failed to get config path: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(path)
	},
}

func init() {
	configCmd.AddCommand(configInitCmd)
	configCmd.AddCommand(configShowCmd)
	configCmd.AddCommand(configPathCmd)
	rootCmd.AddCommand(configCmd)
}
