package ytdlp

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type runnerFunc func(context.Context, ...string) ([]byte, error)

func (function runnerFunc) Run(ctx context.Context, args ...string) ([]byte, error) {
	return function(ctx, args...)
}

func TestSearchFiltersInvalidAndDuplicateEntries(t *testing.T) {
	client := NewClient(runnerFunc(func(_ context.Context, args ...string) ([]byte, error) {
		require.Contains(t, args, "ytsearch2:query")
		return []byte(`{"entries":[
			{"id":"abcDEF123_-","title":"First"},
			{"id":"abcDEF123_-","title":"Duplicate"},
			{"id":"invalid","title":"Invalid"},
			{"id":"xyzABC987_-","title":"Second","thumbnails":[{"url":"https://img.example/second.jpg"}]}
		]}`), nil
	}))

	results, err := client.Search(context.Background(), " query ", 2)

	require.NoError(t, err)
	require.Len(t, results, 2)
	require.Equal(t, "https://i.ytimg.com/vi/abcDEF123_-/hqdefault.jpg", results[0].Thumbnail)
	require.Equal(t, "https://img.example/second.jpg", results[1].Thumbnail)
}

func TestResolveReturnsStreamAndHeaders(t *testing.T) {
	client := NewClient(runnerFunc(func(_ context.Context, args ...string) ([]byte, error) {
		require.Contains(t, args, audioFormatSelector)
		return []byte(`{
			"url":"https://rr1.googlevideo.com/videoplayback?expire=4102444800",
			"ext":"m4a",
			"format_id":"140",
			"acodec":"mp4a.40.2",
			"protocol":"https",
			"http_headers":{"User-Agent":"yt-dlp-agent","Referer":"https://www.youtube.com/"}
		}`), nil
	}))

	stream, err := client.Resolve(context.Background(), "https://www.youtube.com/watch?v=abcDEF123_-")

	require.NoError(t, err)
	require.Equal(t, "audio/mp4", stream.MimeType)
	require.Equal(t, "140", stream.FormatID)
	require.Equal(t, "yt-dlp-agent", stream.Headers["User-Agent"])
	require.False(t, stream.ExpiresAt.IsZero())
}

func TestResolveRejectsVideoOnlyFormat(t *testing.T) {
	client := NewClient(runnerFunc(func(context.Context, ...string) ([]byte, error) {
		return []byte(`{"url":"https://rr1.googlevideo.com/video","ext":"mp4","acodec":"none","protocol":"https"}`), nil
	}))

	_, err := client.Resolve(context.Background(), "https://www.youtube.com/watch?v=abcDEF123_-")

	require.ErrorContains(t, err, "without audio")
}

func TestClientPropagatesRunnerFailure(t *testing.T) {
	client := NewClient(runnerFunc(func(context.Context, ...string) ([]byte, error) {
		return nil, errors.New("boom")
	}))

	_, err := client.Search(context.Background(), "query", 20)

	require.ErrorContains(t, err, "boom")
}

func TestValidateVideoURL(t *testing.T) {
	require.NoError(t, ValidateVideoURL("https://music.youtube.com/watch?v=abcDEF123_-"))
	require.Error(t, ValidateVideoURL("https://example.com/watch?v=abcDEF123_-"))
	require.Error(t, ValidateVideoURL("javascript:alert(1)"))
}

func TestClientLive(t *testing.T) {
	if os.Getenv("MUSICDOCK_LIVE_TESTS") == "" {
		t.Skip("set MUSICDOCK_LIVE_TESTS=1 to run integration tests")
	}
	client, err := NewDefaultClient()
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	results, err := client.Search(ctx, "Limp Bizkit Break Stuff", 3)
	require.NoError(t, err)
	require.NotEmpty(t, results)

	stream, err := client.Resolve(ctx, results[0].URL)
	require.NoError(t, err)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, stream.URL, nil)
	require.NoError(t, err)
	for name, value := range stream.Headers {
		request.Header.Set(name, value)
	}
	request.Header.Set("Range", "bytes=0-1023")
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	defer func() { _ = response.Body.Close() }()
	require.Contains(t, []int{http.StatusOK, http.StatusPartialContent}, response.StatusCode)
	require.True(t, strings.HasPrefix(response.Header.Get("Content-Type"), "audio/"), response.Header.Get("Content-Type"))
}
