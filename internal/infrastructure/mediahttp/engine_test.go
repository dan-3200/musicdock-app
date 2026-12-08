package mediahttp

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"music-app/internal/application/playback/resolve"
	"music-app/internal/infrastructure/youtube"

	"github.com/stretchr/testify/require"
)

type fakeMediaClient struct {
	MediaClient
	resolve func() resolve.Stream
}

func (client fakeMediaClient) Resolve(context.Context, string) (resolve.Stream, error) {
	return client.resolve(), nil
}

func TestMediaProxyForwardsRangeAndRequiredHeaders(t *testing.T) {
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("Range") == "bytes=10-" {
			writer.Header().Set("Content-Range", "bytes */10")
			writer.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
			return
		}
		require.Equal(t, "bytes=5-9", request.Header.Get("Range"))
		require.Equal(t, "required-agent", request.Header.Get("User-Agent"))
		writer.Header().Set("Content-Type", "audio/mp4")
		writer.Header().Set("Content-Range", "bytes 5-9/10")
		writer.Header().Set("Accept-Ranges", "bytes")
		writer.WriteHeader(http.StatusPartialContent)
		_, _ = io.WriteString(writer, "audio")
	}))
	defer upstream.Close()

	client := fakeMediaClient{resolve: func() resolve.Stream {
		return resolve.Stream{URL: upstream.URL, MimeType: "audio/mp4", Headers: map[string]string{"User-Agent": "required-agent"}}
	}}
	engine := NewEngine(client)
	engine.httpClient = upstream.Client()
	path, err := engine.Prepare("https://www.youtube.com/watch?v=abcDEF123_-")
	require.NoError(t, err)

	request := httptest.NewRequest(http.MethodGet, path, nil)
	request.Header.Set("Range", "bytes=5-9")
	response := httptest.NewRecorder()
	engine.ServeHTTP(response, request)

	require.Equal(t, http.StatusPartialContent, response.Code)
	require.Equal(t, "bytes 5-9/10", response.Header().Get("Content-Range"))
	require.Equal(t, "audio", response.Body.String())

	request = httptest.NewRequest(http.MethodGet, path, nil)
	request.Header.Set("Range", "bytes=10-")
	response = httptest.NewRecorder()
	engine.ServeHTTP(response, request)

	require.Equal(t, http.StatusRequestedRangeNotSatisfiable, response.Code)
	require.Equal(t, "bytes */10", response.Header().Get("Content-Range"))
	require.Empty(t, response.Body.String())
}

func TestMediaProxyResolvesAgainAfterForbidden(t *testing.T) {
	var upstreamCalls atomic.Int32
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		if upstreamCalls.Add(1) == 1 {
			writer.WriteHeader(http.StatusForbidden)
			return
		}
		writer.Header().Set("Content-Type", "audio/webm")
		_, _ = io.WriteString(writer, "retry-audio")
	}))
	defer upstream.Close()

	var resolves atomic.Int32
	client := fakeMediaClient{resolve: func() resolve.Stream {
		resolves.Add(1)
		return resolve.Stream{URL: upstream.URL, MimeType: "audio/webm"}
	}}
	engine := NewEngine(client)
	engine.httpClient = upstream.Client()
	path, err := engine.Prepare("https://www.youtube.com/watch?v=abcDEF123_-")
	require.NoError(t, err)

	response := httptest.NewRecorder()
	engine.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))

	require.Equal(t, http.StatusOK, response.Code)
	require.Equal(t, "retry-audio", response.Body.String())
	require.Equal(t, int32(2), resolves.Load())
}

func TestMediaProxyRejectsUnknownTokenAndMethod(t *testing.T) {
	engine := NewEngine(fakeMediaClient{})

	notFound := httptest.NewRecorder()
	engine.ServeHTTP(notFound, httptest.NewRequest(http.MethodGet, mediaRoutePrefix+"unknown", nil))
	require.Equal(t, http.StatusNotFound, notFound.Code)

	method := httptest.NewRecorder()
	engine.ServeHTTP(method, httptest.NewRequest(http.MethodPost, mediaRoutePrefix+strings.Repeat("a", 24), nil))
	require.Equal(t, http.StatusMethodNotAllowed, method.Code)
}

func TestEngineLive(t *testing.T) {
	if os.Getenv("MUSICDOCK_LIVE_TESTS") == "" {
		t.Skip("set MUSICDOCK_LIVE_TESTS=1 to run integration tests")
	}
	client := youtube.NewClient()
	engine := NewEngine(client)
	path, err := engine.Prepare("https://www.youtube.com/watch?v=5abamRO41fE")
	require.NoError(t, err)

	request := httptest.NewRequest(http.MethodGet, path, nil)
	request.Header.Set("Range", "bytes=0-1023")
	response := httptest.NewRecorder()
	engine.ServeHTTP(response, request)

	require.Contains(t, []int{http.StatusOK, http.StatusPartialContent}, response.Code)
	require.True(t, strings.HasPrefix(response.Header().Get("Content-Type"), "audio/"), response.Header().Get("Content-Type"))
	require.NotEmpty(t, response.Body.Bytes())
}
