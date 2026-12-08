package main

import (
	"context"
	"errors"
	"log"

	"github.com/auron-labs/mygo/examples/framework-notes/locales"
	"github.com/auron-labs/mygo/framework/jobs"

	"github.com/auron-labs/mygo"
	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/ui"
)

const (
	updateCheckJob   = "update-check"
	updateInstallJob = "update-install"
)

// checkForUpdates looks for a newer signed version in the background. It
// contacts no server unless the build was made with an update feed and public
// key (the updates section of mygo.json); otherwise Updater.Enabled is false.
func (s *screen) checkForUpdates() {
	// Phones get updates from their store, and the prompt is desktop-only.
	if s.onPhone || !mygo.Updater.Enabled() {
		return
	}
	err := s.jobs.Start(updateCheckJob, func(ctx context.Context, _ jobs.Report) error {
		found, err := mygo.Updater.Check(ctx)
		if err != nil {
			// An unreachable feed is routine for a desktop app; the next launch asks again.
			log.Printf("check for updates: %v", err)
			return nil
		}
		if found != nil {
			s.win.Update(func() { s.update.Set(found) })
		}
		return nil
	})
	if err != nil {
		log.Print(err)
	}
}

func (s *screen) installUpdate() {
	found := s.update.Peek()
	err := s.jobs.Start(updateInstallJob, func(ctx context.Context, report jobs.Report) error {
		return found.Install(ctx, func(downloaded, total int64) { report(int(downloaded>>10), int(total>>10), "") })
	})
	if err != nil && !errors.Is(err, jobs.ErrRunning) {
		log.Print(err)
	}
}

// updateView renders nothing until an update has been found.
func (s *screen) updateView() {
	install := s.jobSignal(updateInstallJob)
	ui.Dynamic(func() {
		found := s.update.Get()
		if found == nil {
			return
		}
		status := install.Get()
		switch {
		case status.started && status.State == jobs.Running:
			components.Text(locales.UpdateInstalling(found.Version))
			components.Progress(status.Fraction()).Label(locales.UpdateProgressLabel())
		case status.started && status.State == jobs.Done:
			components.Text(locales.UpdateInstalled(found.Version))
			components.Button(locales.UpdateRestart(), components.ButtonPrimary).OnClick(func() { mygo.App.Relaunch() })
		default:
			if status.started && status.State == jobs.Failed {
				components.Text(locales.UpdateFailed())
			}
			components.Text(locales.UpdateAvailable(found.Version))
			components.Button(locales.UpdateInstall(), components.ButtonPrimary).OnClick(s.installUpdate)
		}
	})
}
