package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	_ "time/tzdata"

	"github.com/Sownix21/xS-UI/app"
	"github.com/Sownix21/xS-UI/cmd"
	"github.com/Sownix21/xS-UI/logger"
	"github.com/Sownix21/xS-UI/service"
)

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
		select {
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
	} else {
		cmd.ParseCmd()
	}
}
