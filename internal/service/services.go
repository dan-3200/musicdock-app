package service

import (
	"context"
	"music-app/internal/music"
	"time"

	"github.com/hugolgst/rich-go/client"
)

func GetAudioUrl(engine *music.Engine, url string) (string, error) {
	return engine.Prepare(url)
}

func DownloadSong(engine *music.Engine, url string, pathName string) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	return engine.Download(ctx, url, pathName)
}

func SetDiscordPresence(details string, state string) error {
	start := time.Now()
	// O segredo está aqui: o tempo atual + a duração da música
	end := start.Add(time.Duration(199) * time.Second)

	err := client.SetActivity(client.Activity{
		State:      state,
		Details:    details,
		LargeImage: "embedded_background", // Nome da imagem enviada no painel do desenvolvedor
		SmallImage: "",
		LargeText:  "Meu App Wails",
		Timestamps: &client.Timestamps{
			Start: &start,
			End:   &end,
		},
		Buttons: []*client.Button{
			{
				Label: "Listen on MusicDock",
				Url:   "https://seu-site-ou-github.com",
			},
		},
	})
	if err != nil {
		return err
	}

	return nil
}
