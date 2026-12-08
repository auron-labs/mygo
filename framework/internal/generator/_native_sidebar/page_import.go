package main

import (
	"github.com/auron-labs/mygo/framework/jobs"
)

// importPage is the sample import: folder picker, drop zone and job progress.
func importPage(s *screen) { s.importView(s.prefsSignal()) }

// activeImports is the navigation badge: the number of running imports. It reads
// the job as a signal, so a badge showing it follows the job.
func activeImports(s *screen) int {
	if status := s.jobSignal(importJobName).Get(); status.started && status.State == jobs.Running {
		return 1
	}
	return 0
}
