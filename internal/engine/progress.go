package engine

import (
	"regexp"
	"strconv"
)

var progressRegex = regexp.MustCompile(`(\d+\.\d+)%`)

func ParseProgress(line string) (int, bool) {
	m := progressRegex.FindStringSubmatch(line)
	if len(m) < 2 {
		return 0, false
	}
	p, _ := strconv.ParseFloat(m[1], 64)
	return int(p), true
}
