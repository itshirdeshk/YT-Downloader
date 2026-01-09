package engine

import (
	"bufio"
	"io"
	"os/exec"
)

type Event struct {
	Line string
	Done bool
	Err  error
}

func Run(args []string, events chan<- Event) {
	cmd := exec.Command("yt-dlp", args...)

	stdout, _ := cmd.StdoutPipe()
	cmd.Stderr = io.Discard

	_ = cmd.Start()

	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		events <- Event{Line: scanner.Text()}
	}

	err := cmd.Wait()
	events <- Event{Done: true, Err: err}
}
