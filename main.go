package main

import (
	"github.com/itshirdeshk/yt-downloder/cmd"
)

func main() {
	if err := checkDeps("yt-dlp"); err != nil {
		panic(err)
	}
	if err := checkDeps("ffmpeg"); err != nil {
		panic(err)
	}
	cmd.Execute()
}
