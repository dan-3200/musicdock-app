package main

import (
	"errors"
	"log"
	"net"
	"net/http"
	"runtime"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	appassets "music-app"
	music "music-app/internal/infrastructure/mediahttp"
	"music-app/internal/infrastructure/wails"
	"music-app/internal/infrastructure/youtube"
)

func main() {
	var mainWindow *application.WebviewWindow
	youtubeClient := youtube.NewClient()
	musicEngine := music.NewEngine(youtubeClient)

	var mediaOrigin string
	if runtime.GOOS == "linux" {
		// WebKitGTK fails to play ranged media over the Wails URI scheme.
		listener, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			log.Fatalf("starting local audio server: %v", err)
		}
		mediaOrigin = "http://" + listener.Addr().String()
		mediaServer := &http.Server{
			Handler:           musicEngine,
			ReadHeaderTimeout: 5 * time.Second,
			IdleTimeout:       30 * time.Second,
		}
		defer func() {
			if err := mediaServer.Close(); err != nil {
				log.Printf("closing local audio server: %v", err)
			}
		}()
		go func() {
			if err := mediaServer.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
				log.Printf("local audio server: %v", err)
			}
		}()
	}

	app := application.New(application.Options{
		Name:        "MusicDock",
		Description: "MusicDock desktop music player",
		Assets: application.AssetOptions{
			Handler:    application.AssetFileServerFS(appassets.Frontend),
			Middleware: musicEngine.Middleware,
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "com.daniel.musicdock",
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				if mainWindow != nil {
					mainWindow.Restore()
					mainWindow.Show().Focus()
				}
			},
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
		Linux: application.LinuxOptions{
			ApplicationID: "com.daniel.musicdock",
		},
	})

	mainWindow = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:               "main",
		Title:              "MusicDock Engine",
		Width:              480,
		Height:             480,
		Frameless:          true,
		DisableResize:      true,
		BackgroundType:     application.BackgroundTypeTransparent,
		BackgroundColour:   application.NewRGBA(40, 40, 43, 0),
		ZoomControlEnabled: false,
		URL:                "/",
		Windows: application.WindowsWindow{
			BackdropType:                      application.None,
			DisableFramelessWindowDecorations: true,
		},
		Mac: application.MacWindow{
			TitleBar:   application.MacTitleBarHidden,
			Backdrop:   application.MacBackdropTransparent,
			Appearance: application.NSAppearanceNameDarkAqua,
		},
		Linux: application.LinuxWindow{
			WindowIsTranslucent: true,
			WebviewGpuPolicy:    application.WebviewGpuPolicyOnDemand,
		},
	})

	handler := wails.NewHandler(app, mainWindow, appassets.Resources, musicEngine, mediaOrigin)
	app.RegisterService(application.NewService(handler))

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
