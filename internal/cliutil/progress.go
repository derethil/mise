package cliutil

import "fmt"

type Progress struct {
	Label     string
	Status    string
	Total     int64
	Completed int64
}

func (p Progress) done() bool {
	return p.Total > 0 && p.Completed >= p.Total
}

type ProgressFunc func(Progress) error

func PrintProgress() ProgressFunc {
	lastStatus := ""
	lineOpen := false

	return func(p Progress) error {
		if lastStatus != "" && p.Status == lastStatus && !lineOpen {
			return nil
		}

		if lineOpen && p.Status != lastStatus {
			fmt.Println()
		}
		lastStatus = p.Status

		if p.Total > 0 {
			pct := float64(p.Completed) / float64(p.Total) * 100
			fmt.Printf("\r%s: %s %.1f%%", p.Label, p.Status, pct)
		} else {
			fmt.Printf("\r%s: %s", p.Label, p.Status)
		}

		lineOpen = !p.done()
		if !lineOpen {
			fmt.Println()
		}

		return nil
	}
}
