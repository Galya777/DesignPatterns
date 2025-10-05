package scan

import (
	"fmt"
	"time"
)

type ProgressReporter struct {
	start time.Time
}

func NewProgressReporter() *ProgressReporter {
	return &ProgressReporter{start: time.Now()}
}

func (p *ProgressReporter) Update(msg string) {
	fmt.Printf("\r%s (elapsed %s)", msg, time.Since(p.start).Round(time.Second))
}
