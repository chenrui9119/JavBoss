package main

import (
	"context"
	"errors"
	"log"
	"sync/atomic"

	"javboss/internal/common"
	"javboss/internal/update"
	"javboss/internal/util"
)

// userRequestedQuit is set when the tray Exit action initiates shutdown.
// A context cancellation without this flag came from a signal (SIGTERM /
// SIGINT) and is reported as errStoppedBySignal so a supervising launchd
// (KeepAlive.SuccessfulExit=false) restarts the service, while a deliberate
// tray exit keeps it down.
var userRequestedQuit atomic.Bool

var errStoppedBySignal = errors.New("stopped by signal")

func serveWithReleaseControls(ctx context.Context, stop context.CancelFunc, url, remoteURL string, logger *log.Logger, serve func() error) error {
	if buildMode != "release" || common.ContainerMode() {
		return serve()
	}
	err := serveWithControls(stop, serve, func() {
		runReleaseControls(ctx, stop, url, remoteURL, logger)
	})
	if err == nil && ctx.Err() != nil && !userRequestedQuit.Load() {
		return errStoppedBySignal
	}
	return err
}

// Keep the UI on the calling thread and wait for HTTP shutdown before releasing
// the database, player, logs and single-instance lock in main.
func serveWithControls(stop context.CancelFunc, serve func() error, controls func()) error {
	done := make(chan error, 1)
	go func() {
		done <- serve()
		stop()
	}()
	controls()
	stop()
	return <-done
}

func openReleasePageOnStartup(url string, logger *log.Logger) {
	if !update.RestartedAfterUpdate() {
		openReleasePage(url, logger)
	}
}

func openReleasePage(url string, logger *log.Logger) {
	if err := util.OpenFile(url); err != nil {
		logger.Printf("open browser failed: %v", err)
	}
}
