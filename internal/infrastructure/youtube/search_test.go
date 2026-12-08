package youtube

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"music-app/internal/application/discovery/search"

	"github.com/stretchr/testify/require"
)

type searchTransport func(*http.Request) (*http.Response, error)

func (transport searchTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

func TestSearchStopsAtGoogleChallengeAndPausesRetries(t *testing.T) {
	calls := 0
	client := &Client{httpClient: &http.Client{Transport: searchTransport(func(req *http.Request) (*http.Response, error) {
		calls++
		require.Equal(t, "www.youtube.com", req.URL.Hostname())
		return &http.Response{
			StatusCode: http.StatusFound,
			Header:     http.Header{"Location": {"https://www.google.com/sorry/index?q=challenge"}},
			Body:       http.NoBody,
			Request:    req,
		}, nil
	})}}

	_, err := client.Search(t.Context(), "Jungle - Casio", 20)
	require.ErrorIs(t, err, errSearchRateLimited)
	_, err = client.Search(t.Context(), "her", 20)
	require.ErrorIs(t, err, errSearchRateLimited)
	require.Equal(t, 1, calls)
}

func TestSearchRetriesWithoutFilterWhenResponseIsEmpty(t *testing.T) {
	var filters []string
	client := &Client{httpClient: &http.Client{Transport: searchTransport(func(req *http.Request) (*http.Response, error) {
		filter := req.URL.Query().Get("sp")
		filters = append(filters, filter)
		require.Equal(t, "Limp Bizkit Break Stuff", req.URL.Query().Get("search_query"))
		page := `<script>var ytInitialData = {"contents":[]};</script>`
		if filter == "" {
			page = `<script>var ytInitialData = {"contents":[{"videoRenderer":{"videoId":"ZpUYjpKg9KY","title":{"simpleText":"Break Stuff"}}}]};</script>`
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(page))}, nil
	})}}

	results, err := client.Search(t.Context(), "  Limp   Bizkit Break Stuff  ", 20)
	require.NoError(t, err)
	require.Equal(t, []string{"EgIQAQ==", ""}, filters)
	require.Len(t, results, 1)
	require.Equal(t, "ZpUYjpKg9KY", results[0].ID)
}

func TestParseSearchVideosPage(t *testing.T) {
	body := []byte(`<html><script>
var ytInitialData = {
  "contents": [
    {"videoRenderer": {
      "videoId": "abcDEF123_-",
      "title": {"runs": [{"text": "Uma "}, {"text": "música &amp; vídeo"}]},
      "thumbnail": {"thumbnails": [{"url": "https://img.example/small.jpg"}, {"url": "//img.example/large.jpg"}]}
    }},
    {"nested": {"videoRenderer": {
      "videoId": "xyzABC987_-",
      "title": {"simpleText": "Segundo resultado"}
    }}},
    {"videoRenderer": {
      "videoId": "abcDEF123_-",
      "title": {"simpleText": "Duplicado"}
    }},
    {"videoRenderer": {
      "videoId": "inválido",
      "title": {"simpleText": "Ignorar"}
    }}
  ]
};
</script></html>`)

	results, err := parseSearchVideosPage(body, 20)

	require.NoError(t, err)
	require.Equal(t, []search.Result{
		{
			ID:        "abcDEF123_-",
			Title:     "Uma música & vídeo",
			Thumbnail: "https://img.example/large.jpg",
			URL:       "https://www.youtube.com/watch?v=abcDEF123_-",
		},
		{
			ID:        "xyzABC987_-",
			Title:     "Segundo resultado",
			Thumbnail: "https://i.ytimg.com/vi/xyzABC987_-/hqdefault.jpg",
			URL:       "https://www.youtube.com/watch?v=xyzABC987_-",
		},
	}, results)
}

func TestParseSearchVideosPageHandlesBracesInsideStrings(t *testing.T) {
	body := []byte(`<script>window["ytInitialData"] = {"contents":[{"videoRenderer":{"videoId":"abcDEF123_-","title":{"simpleText":"Faixa } especial"}}}]};</script>`)

	results, err := parseSearchVideosPage(body, 20)

	require.NoError(t, err)
	require.Len(t, results, 1)
	require.Equal(t, "Faixa } especial", results[0].Title)
}

func TestParseSearchVideosPageRejectsMissingInitialData(t *testing.T) {
	_, err := parseSearchVideosPage([]byte(`<html>sem dados</html>`), 20)

	require.ErrorContains(t, err, "ytInitialData")
}
