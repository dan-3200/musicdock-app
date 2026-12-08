package mediahttp

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"music-app/internal/infrastructure/ytdlp"

	"github.com/stretchr/testify/require"
)

type fakeRunner func(context.Context, ...string) ([]byte, error)

func (runner fakeRunner) Run(ctx context.Context, args ...string) ([]byte, error) {
	return runner(ctx, args...)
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

	client := ytdlp.NewClient(fakeRunner(func(context.Context, ...string) ([]byte, error) {
		return []byte(fmt.Sprintf(`{
			"url":%q,"ext":"m4a","format_id":"140","acodec":"mp4a.40.2",
			"protocol":"https","http_headers":{"User-Agent":"required-agent"}
		}`, upstream.URL)), nil
	}))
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
	client := ytdlp.NewClient(fakeRunner(func(context.Context, ...string) ([]byte, error) {
		resolves.Add(1)
		return []byte(fmt.Sprintf(`{
			"url":%q,"ext":"webm","format_id":"251","acodec":"opus","protocol":"https"
		}`, upstream.URL)), nil
	}))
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
	engine := NewEngine(ytdlp.NewClient(fakeRunner(func(context.Context, ...string) ([]byte, error) {
		return nil, nil
	})))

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
	client, err := ytdlp.NewDefaultClient()
	require.NoError(t, err)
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
