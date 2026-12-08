package youtube

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestOpenAudioJoinsChunksForOpenEndedRange(t *testing.T) {
	audio := bytes.Repeat([]byte("audio"), mediaChunkSize/5+100)
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		http.ServeContent(w, r, "track.m4a", time.Time{}, bytes.NewReader(audio))
	}))
	defer server.Close()

	ctx := t.Context()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL, nil)
	require.NoError(t, err)
	req.Header.Set("Range", "bytes=5-")
	response, err := OpenAudio(ctx, server.Client(), req, int64(len(audio)))
	require.NoError(t, err)
	defer func() { _ = response.Body.Close() }()

	require.Equal(t, http.StatusPartialContent, response.StatusCode)
	require.EqualValues(t, len(audio)-5, response.ContentLength)
	result, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	require.Equal(t, audio[5:], result)
	require.EqualValues(t, 2, requests.Load())
}

func TestClientLive(t *testing.T) {
	if os.Getenv("MUSICDOCK_LIVE_TESTS") == "" {
		t.Skip("set MUSICDOCK_LIVE_TESTS=1 to query YouTube")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()

	const id = "NMRhx71bGo4"
	client := NewClient()
	results, err := client.Search(ctx, id, 5)
	require.NoError(t, err)
	require.NotEmpty(t, results)
	require.Equal(t, id, results[0].ID)
	t.Logf("search returned %d results", len(results))

	path := filepath.Join(t.TempDir(), "track.m4a")
	require.NoError(t, client.Download(ctx, results[0].URL, path))
	info, err := os.Stat(path)
	require.NoError(t, err)
	require.Greater(t, info.Size(), int64(mediaChunkSize))
	t.Logf("downloaded %d bytes", info.Size())
}
