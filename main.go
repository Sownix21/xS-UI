package main

import (
	_ "embed"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/Sownix21/xS-UI/app"
	"github.com/Sownix21/xS-UI/cmd"
	"github.com/Sownix21/xS-UI/logger"
	"github.com/Sownix21/xS-UI/service"
)

//go:embed install.sh
var installerScript []byte

func runApp() {
	app := app.NewApp()

	err := app.Init()
	if err != nil {
		log.Fatal(err)
	}

	err = app.Start()
	if err != nil {
		log.Fatal(err)
	}

	sigCh := make(chan os.Signal, 1)
	// Trap shutdown signals
	signal.Notify(sigCh, syscall.SIGHUP, syscall.SIGTERM, os.Interrupt)
	defer signal.Stop(sigCh)
	for {
		var timeout <-chan time.Time
		if app.TrialDeadline > 0 {
			timeout = time.After(time.Until(time.Unix(app.TrialDeadline, 0)))
		}
		select {
		case <-timeout:
			restored, err := service.RestoreListenerTrial(false)
			if err != nil {
				logger.Error("listener rollback:", err)
				app.TrialDeadline = time.Now().Unix() + 1
				continue
			}
			app.TrialDeadline = 0
			if !restored {
				continue
			}
			logger.Warning("listener confirmation expired; restoring previous address")
		case sig := <-sigCh:
			if sig != syscall.SIGHUP {
				app.Stop()
				return
			}
		case <-service.PanelRestarts():
		}
		if err := app.RestartApp(); err != nil {
			logger.Error("panel restart failed: ", err)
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
