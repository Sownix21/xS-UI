package main

import (
	_ "embed"
	"errors"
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

	err = panel.Start()
	if err != nil {
		log.Fatal(err)
	}

	sigCh := make(chan os.Signal, 1)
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
		if err := panel.RestartApp(); err != nil {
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
