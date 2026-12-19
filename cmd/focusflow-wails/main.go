//go:build windows

package main

import (
	"flag"
	"log"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"

	"focusflow/frontend"
	"focusflow/internal/assets"
	"focusflow/internal/platform"
	"focusflow/internal/wailsapp"
)

const instanceID = "Oryn"

func main() {
	openSettings := flag.Bool("settings", false, "open the settings window on startup")
	flag.Parse()

	// Claim the single-instance mutex before opening the database or starting
	// background services, so a secondary launch exits without touching them.
	var svc *wailsapp.FocusService
	inst, acquired, err := platform.AcquireInstance(instanceID, func(msg string) {
		if msg == "settings" && svc != nil {
			svc.OpenSettings()
		}
	})
	if err == nil && !acquired {
		if *openSettings {
			_ = platform.SendInstanceMessage(instanceID, "settings")
		}
		os.Exit(0)
	}
	if inst != nil {
		defer inst.Release()
	}
	if err != nil {
		log.Printf("single-instance guard unavailable: %v", err)
	}

	svc, err = wailsapp.NewFocusService()
	if err != nil {
		log.Fatalf("failed to initialize Oryn service: %v", err)
	}
	defer svc.Close()

	app := application.New(application.Options{
		Name:        "Oryn",
		Description: "A pixel-art desktop panel for Windows",
		Icon:        assets.OrynIcon,
		Services: []application.Service{
			application.NewService(svc),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(frontend.Dist),
		},
		Windows: application.WindowsOptions{
			DisableQuitOnLastWindowClosed: true,
		},
	})

	state := svc.GetState()
	mon := platform.SelectMonitor(state.Monitors, state.Config.Panel.Monitor)
	scale := mon.Scale
	if scale <= 0 {
		scale = 1
	}
	initialW := int(float64(mon.Width) * float64(state.Config.Panel.WidthPercent) / 100)
	initialH := int(float64(state.Config.Panel.Height) * scale)

	// The floating pixel-glass panel. Native placement (ApplyGeometry) pins it
	// to the top of the chosen monitor in physical pixels.
	panelWin := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "panel",
		Title:            "Oryn Panel",
		URL:              "/#/panel",
		Width:            initialW,
		Height:           initialH,
		X:                0,
		Y:                0,
		InitialPosition:  application.WindowXY,
		Frameless:        true,
		AlwaysOnTop:      state.Config.Panel.AlwaysOnTop,
		DisableResize:    true,
		BackgroundType:   application.BackgroundTypeTranslucent,
		BackgroundColour: application.NewRGBA(27, 20, 32, 220),
		Windows: application.WindowsWindow{
			BackdropType:                      application.Acrylic,
			HiddenOnTaskbar:                   true,
			Theme:                             application.Dark,
			DisableFramelessWindowDecorations: true,
		},
	})

	// The opaque settings window (native title bar keeps it easy to move).
	settingsWin := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "settings",
		Title:            "Oryn — Control Room",
		URL:              "/#/settings",
		Width:            1080,
		Height:           740,
		MinWidth:         880,
		MinHeight:        600,
		InitialPosition:  application.WindowCentered,
		Hidden:           !*openSettings,
		BackgroundType:   application.BackgroundTypeSolid,
		BackgroundColour: application.NewRGB(251, 243, 230),
		CloseButtonState: application.ButtonEnabled,
		Windows: application.WindowsWindow{
			Theme: application.Light,
		},
	})

	// One opaque popup window reused for Launcher, Quick Settings and Calendar.
	popupWin := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "popup",
		Title:            "Oryn Popover",
		URL:              "/#/popup",
		Width:            420,
		Height:           760,
		X:                100,
		Y:                80,
		InitialPosition:  application.WindowXY,
		Frameless:        true,
		AlwaysOnTop:      true,
		DisableResize:    true,
		Hidden:           true,
		HideOnFocusLost:  true,
		HideOnEscape:     true,
		BackgroundType:   application.BackgroundTypeSolid,
		BackgroundColour: application.NewRGB(251, 243, 230),
		Windows: application.WindowsWindow{
			HiddenOnTaskbar: true,
		},
	})

	svc.AttachWindows(app, panelWin, settingsWin, popupWin)
	go svc.WaitForWindows()

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
