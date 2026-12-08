package main

import (
	"embed"
	"errors"
	"log"
	"net"
	"net/http"
	"runtime"
	"time"

	music "music-app/internal/infrastructure/mediahttp"
	"music-app/internal/infrastructure/wails"
	"music-app/internal/infrastructure/ytdlp"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed all:img/*
var resources embed.FS

func main() {
	var mainWindow *application.WebviewWindow
	youtubeClient, err := ytdlp.NewDefaultClient()
	if err != nil {
		log.Fatalf("initializing yt-dlp: %v", err)
	}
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
			Handler:    application.AssetFileServerFS(assets),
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
	})

	handler := wails.NewHandler(app, mainWindow, resources, musicEngine, mediaOrigin)
	app.RegisterService(application.NewService(handler))

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
