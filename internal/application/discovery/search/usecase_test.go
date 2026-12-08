package search_test

import (
	"context"
	"github.com/stretchr/testify/require"
	"music-app/internal/application/discovery/search"
	"testing"
)

type searchFunc func(context.Context, string, int) ([]search.Result, error)

func (f searchFunc) Search(ctx context.Context, query string, limit int) ([]search.Result, error) {
	return f(ctx, query, limit)
}

func TestSearchVideosMapsResults(t *testing.T) {
	client := searchFunc(func(_ context.Context, query string, limit int) ([]search.Result, error) {
		require.Equal(t, "  Limp  Bizkit Break Stuff ", query)
		require.Equal(t, 20, limit)
		return []search.Result{{
			ID: "abcDEF123_-", Title: "Break Stuff", Thumbnail: "https://img.example/cover.jpg",
			URL: "https://www.youtube.com/watch?v=abcDEF123_-",
		}}, nil
	})

	results, err := search.SearchVideos(client, "  Limp  Bizkit Break Stuff ")

	require.NoError(t, err)
	require.Equal(t, []search.VideoResult{{
		ID:        "abcDEF123_-",
		Title:     "Break Stuff",
		Thumbnail: "https://img.example/cover.jpg",
		Url:       "https://www.youtube.com/watch?v=abcDEF123_-",
	}}, results)
}
