package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Read only the private work directory in this disposable app. The warmup
// and every earlier successful build are still there, including after repair.
func traceBuild(dir string, save, end time.Time) (string, error) {
	work := filepath.Join(dir, ".tram-watchtrace")
	entries, err := os.ReadDir(work)
	if err != nil {
		return "", errors.New("cannot read watchtrace directory")
	}
	if drift := (end.Round(0).Sub(save.Round(0)) - end.Sub(save)).Abs(); drift > time.Millisecond {
		return "", fmt.Errorf("clock changed by %v during save", drift)
	}
	var detail string
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		var from, to, elapsed int64
		if _, err := fmt.Sscanf(entry.Name(), "%d-%d-%d-build-", &from, &to, &elapsed); err != nil {
			return "", errors.New("invalid watchtrace timestamps")
		}
		start, built := time.Unix(0, from), time.Unix(0, to)
		if built.Before(save) {
			continue
		}
		if detail != "" || start.Before(save) || built.After(end) || !built.After(start) || elapsed <= 0 {
			return "", errors.New("ambiguous or inconsistent live build times")
		}
		if drift := (built.Sub(start) - time.Duration(elapsed)).Abs(); drift > time.Millisecond {
			return "", fmt.Errorf("clock changed by %v during build", drift)
		}
		actions, err := readBuildTimes(filepath.Join(work, entry.Name()))
		if err != nil {
			return "", err
		}
		if actions.multipleLinks || !actions.within(start, built) {
			return "", errors.New("ambiguous link or actions outside live build")
		}
		detail = actions.buildDetail(start, built)
	}
	if detail == "" {
		return "", errors.New("no go build action graph for live save")
	}
	return detail, nil
}
