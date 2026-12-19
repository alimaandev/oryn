//go:build windows

package main

import (
	"flag"
	"log"
	"os"

	fyneapp "fyne.io/fyne/v2/app"

	"focusflow/internal/app"
	"focusflow/internal/platform"
)

const instanceID = "FocusFlow"

func main() {
	openSettings := flag.Bool("settings", false, "open the settings window on startup")
	flag.Parse()

	var application *app.App

	inst, acquired, err := platform.AcquireInstance(instanceID, func(msg string) {
		if application == nil {
			return
		}
		switch msg {
		case "settings":
			application.OpenSettings("")
		}
	})
	if err != nil {
		log.Printf("single-instance guard unavailable: %v", err)
	} else if !acquired {
		if *openSettings {
			_ = platform.SendInstanceMessage(instanceID, "settings")
		}
		os.Exit(0)
	}
	if inst != nil {
		defer inst.Release()
	}

	fa := fyneapp.NewWithID("com.focusflow.panel")
	application, err = app.New(fa)
	if err != nil {
		log.Fatalf("failed to initialize FocusFlow: %v", err)
	}

	application.Start(*openSettings)
	fa.Run()
	application.Quit()
}
