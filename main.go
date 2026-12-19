package main

import (
	_ "embed"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/Sownix21/xS-UI/app"
	"github.com/Sownix21/xS-UI/cmd"
	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/logger"
	"github.com/Sownix21/xS-UI/service"
)

//go:embed install.sh
var installerScript []byte

func runApp() {
	panel := app.NewApp()

	err := panel.Init()
	if err != nil {
		log.Fatal(err)
	}

	sigCh := make(chan os.Signal, 1)
	// Catch SIGHUP before Start. Start brings the panel up and only then
	// waits for the core, and Restart App or a backup restore in the panel
	// sends SIGHUP. Uncaught it kills the process, a clean exit to systemd.
	// Caught, it is held in sigCh and restarts the app after Start returns.
	signal.Notify(sigCh, syscall.SIGHUP)

	err = panel.Start()
	if err != nil {
		log.Fatal(err)
	}

	// Trap shutdown signals
	signal.Notify(sigCh, syscall.SIGHUP, syscall.SIGTERM, os.Interrupt)
	defer signal.Stop(sigCh)
	for {
		var timeout <-chan time.Time
		if panel.TrialDeadline > 0 {
			timeout = time.After(time.Until(time.Unix(panel.TrialDeadline, 0)))
		}
		select {
		case <-timeout:
			restored, err := service.RestoreListenerTrial(false)
			if err != nil {
				logger.Error("listener rollback:", err)
				panel.TrialDeadline = time.Now().Unix() + 1
				continue
			}
			panel.TrialDeadline = 0
			if !restored {
				continue
			}
			logger.Warning("listener confirmation expired; restoring previous address")
		case sig := <-sigCh:
			if sig != syscall.SIGHUP {
				panel.Stop()
				return
			}
		case <-service.PanelRestarts():
		}
		err := restartApp(panel)
		if err != nil && !errors.Is(err, app.ErrListenerRestored) && database.RevertImport() {
			err = restartApp(panel)
		}
		database.ImportSettled()
		if err != nil {
			if db := database.GetDB(); db != nil {
				service.RecordEvent(db, "panel.failed", "Restart")
			}
			if !errors.Is(err, app.ErrListenerRestored) {
				panel.Stop()
				log.Fatal("panel restart failed: ", err)
			}
			logger.Warning("panel restart: ", err)
		}
	}
}

// restartApp restarts the app, and returns a panic as an error: a stored path
// gin cannot register a route under panics on start.
func restartApp(a *app.APP) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return a.RestartApp()
}

func main() {
	if len(os.Args) < 2 {
		runApp()
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "installer-script" {
		if _, err := os.Stdout.Write(installerScript); err != nil {
			log.Fatal(err)
		}
		return
	}
	cmd.ParseCmd()
}
