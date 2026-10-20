package service

import (
	"context"
	"strings"
	"testing"

	"music-app/internal/ytdlp"

	"github.com/stretchr/testify/require"
)

type runnerFunc func(context.Context, ...string) ([]byte, error)

func (function runnerFunc) Run(ctx context.Context, args ...string) ([]byte, error) {
	return function(ctx, args...)
}

func TestSearchVideosMapsYTDLPResults(t *testing.T) {
	client := ytdlp.NewClient(runnerFunc(func(_ context.Context, args ...string) ([]byte, error) {
		require.Contains(t, args, "ytsearch20:Limp Bizkit Break Stuff")
		return []byte(`{"entries":[{"id":"abcDEF123_-","title":"Break Stuff","thumbnail":"https://img.example/cover.jpg"}]}`), nil
	}))

	results, err := SearchVideos(client, "  Limp  Bizkit Break Stuff ")

	require.NoError(t, err)
	require.Equal(t, []VideoResult{{
		ID:        "abcDEF123_-",
		Title:     "Break Stuff",
		Thumbnail: "https://img.example/cover.jpg",
		Url:       "https://www.youtube.com/watch?v=abcDEF123_-",
	}}, results)
}

func TestParseSearchSuggestionsNormalizesDeduplicatesAndLimits(t *testing.T) {
	body := `[
      "funk",
      [" funk ", "FUNK MIX", "funk   mix", "funk antigo", "funk 2026", "funk remix", "funk playlist", "funk brasil", "funk novo", "funk hits", "funk extra"]
    ]`

	suggestions, err := parseSearchSuggestions([]byte(body), "  funk  ")

	require.NoError(t, err)
	require.Equal(t, []string{
		"FUNK MIX",
		"funk antigo",
		"funk 2026",
		"funk remix",
		"funk playlist",
		"funk brasil",
		"funk novo",
		"funk hits",
	}, suggestions)
}

func TestParseSearchSuggestionsRejectsUnexpectedPayload(t *testing.T) {
	_, err := parseSearchSuggestions([]byte(`["funk", {"unexpected": true}]`), "funk")
	require.ErrorContains(t, err, "suggestion list")
}

func TestNormalizeSearchQuery(t *testing.T) {
	require.Equal(t, "música para trabalhar", normalizeSearchQuery("  música\tpara\n trabalhar  "))
}

func TestReadLimitedBody(t *testing.T) {
	body, err := readLimitedBody(strings.NewReader("1234"), 4)
	require.NoError(t, err)
	require.Equal(t, "1234", string(body))

	_, err = readLimitedBody(strings.NewReader("12345"), 4)
	require.ErrorContains(t, err, "exceeded")
}
