package search_test

import (
	"context"
	"github.com/stretchr/testify/require"
	"music-app/internal/application/discovery/search"
	"music-app/internal/infrastructure/ytdlp"
	"testing"
)

type runnerFunc func(context.Context, ...string) ([]byte, error)

func (f runnerFunc) Run(ctx context.Context, args ...string) ([]byte, error) { return f(ctx, args...) }

func TestSearchVideosMapsYTDLPResults(t *testing.T) {
	client := ytdlp.NewClient(runnerFunc(func(_ context.Context, args ...string) ([]byte, error) {
		require.Contains(t, args, "ytsearch20:Limp Bizkit Break Stuff")
		return []byte(`{"entries":[{"id":"abcDEF123_-","title":"Break Stuff","thumbnail":"https://img.example/cover.jpg"}]}`), nil
	}))

	results, err := search.SearchVideos(client, "  Limp  Bizkit Break Stuff ")

	require.NoError(t, err)
	require.Equal(t, []search.VideoResult{{
		ID:        "abcDEF123_-",
		Title:     "Break Stuff",
		Thumbnail: "https://img.example/cover.jpg",
		Url:       "https://www.youtube.com/watch?v=abcDEF123_-",
	}}, results)
}
