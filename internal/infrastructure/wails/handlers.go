package wails

import (
	"context"
	"embed"
	"runtime"

	"music-app/internal/application/discovery/search"
	"music-app/internal/application/discovery/suggestions"
	"music-app/internal/application/download/audio"
	"music-app/internal/application/playback/prepare"
	music "music-app/internal/infrastructure/mediahttp"
	suggestionclient "music-app/internal/infrastructure/suggestions"

	"github.com/hugolgst/rich-go/client"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type Handler struct {
	app         *application.App
	window      *application.WebviewWindow
	tray        *trayManager
	engine      *music.Engine
	mediaOrigin string
}

func NewHandler(app *application.App, window *application.WebviewWindow, resources embed.FS, engine *music.Engine, mediaOrigin string) *Handler {
	handler := &Handler{app: app, window: window, engine: engine, mediaOrigin: mediaOrigin}
	enabled := runtime.GOOS != "android" && loadTrayPreference()
	handler.tray = newTrayManager(app, window, resources, enabled)
	if enabled {
		handler.tray.StartIfEnabled()
	}
	return handler
}

func (handler *Handler) ServiceStartup(context.Context, application.ServiceOptions) error {
	return nil
}

func (handler *Handler) ServiceShutdown() error {
	client.Logout()
	return nil
}

func (handler *Handler) SaveSongDialog(songName string) (string, error) {
	dialog := handler.app.Dialog.SaveFileWithOptions(&application.SaveFileDialogOptions{
		Title:                "Salvar Música",
		Filename:             songName + ".m4a",
		CanCreateDirectories: true,
		Window:               handler.window,
	})
	return dialog.AddFilter("Audio Files (*.m4a)", "*.m4a").PromptForSingleSelection()
}

func (handler *Handler) DownloadSong(url string, pathName string) error {
	return audio.Execute(context.Background(), handler.engine, audio.Input{URL: url, Destination: pathName})
}

func (handler *Handler) GetAudioUrl(url string) (string, error) {
	path, err := prepare.Execute(handler.engine, prepare.Input{URL: url})
	if err != nil {
		return "", err
	}
	return handler.mediaOrigin + path, nil
}

func (handler *Handler) GetSearchSuggestions(query string) ([]string, error) {
	return suggestions.Execute(suggestionclient.Provider{}, suggestions.Input{Query: query})
}

func (handler *Handler) SearchVideos(query string) ([]search.VideoResult, error) {
	return search.SearchVideos(handler.engine.Client(), query)
}

func (handler *Handler) GetTrayIconEnabled() bool {
	return handler.tray.Enabled()
}

func (handler *Handler) SetTrayIconEnabled(enabled bool) error {
	return handler.tray.SetEnabled(enabled)
}
