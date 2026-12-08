package youtube

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"music-app/internal/application/discovery/search"
)

const maxSearchResponseBytes = 8 << 20

var initialDataAssignment = regexp.MustCompile(`(?:\b(?:var\s+)?ytInitialData|window\[\s*["']ytInitialData["']\s*\])\s*=\s*\{`)

func (client *Client) Search(ctx context.Context, query string, limit int) ([]search.Result, error) {
	query = normalizeSearchQuery(query)
	if query == "" {
		return []search.Result{}, nil
	}

	limit = max(1, limit)
	results, err := client.searchPage(ctx, query, limit, true)
	if len(results) > 0 || errors.Is(err, errSearchRateLimited) || ctx.Err() != nil {
		return results, err
	}

	fallback, fallbackErr := client.searchPage(ctx, query, limit, false)
	if errors.Is(fallbackErr, errSearchRateLimited) {
		return nil, fallbackErr
	}
	if fallbackErr != nil {
		return nil, errors.Join(err, fallbackErr)
	}
	return fallback, nil
}

func (client *Client) searchPage(ctx context.Context, query string, limit int, videosOnly bool) ([]search.Result, error) {
	if time.Now().UnixNano() < client.searchPausedUntil.Load() {
		return nil, errSearchRateLimited
	}
	params := url.Values{"search_query": {query}}
	if videosOnly {
		params.Set("sp", "EgIQAQ==")
	}
	req, err := newSearchRequest(ctx, "https://www.youtube.com/results?"+params.Encode())
	if err != nil {
		return nil, err
	}
	searchHTTP := *client.httpClient
	searchHTTP.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	resp, err := searchHTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("searching YouTube: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if searchWasRateLimited(resp) {
		client.pauseSearch(resp.Header.Get("Retry-After"))
		return nil, errSearchRateLimited
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("YouTube search returned %s", resp.Status)
	}

	body, err := readLimitedBody(resp.Body, maxSearchResponseBytes)
	if err != nil {
		return nil, fmt.Errorf("reading YouTube search response: %w", err)
	}
	return parseSearchVideosPage(body, limit)
}

func normalizeSearchQuery(query string) string {
	return strings.Join(strings.Fields(query), " ")
}

func newSearchRequest(ctx context.Context, endpoint string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/json;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "pt-BR,pt;q=0.9,en;q=0.7")
	return req, nil
}

func readLimitedBody(reader io.Reader, limit int64) ([]byte, error) {
	body, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > limit {
		return nil, fmt.Errorf("response exceeded %d bytes", limit)
	}
	return body, nil
}

type youtubeText struct {
	SimpleText string `json:"simpleText"`
	Runs       []struct {
		Text string `json:"text"`
	} `json:"runs"`
}

func (text youtubeText) String() string {
	if text.SimpleText != "" {
		return strings.TrimSpace(html.UnescapeString(text.SimpleText))
	}

	var title strings.Builder
	for _, run := range text.Runs {
		title.WriteString(run.Text)
	}
	return strings.TrimSpace(html.UnescapeString(title.String()))
}

type youtubeVideoRenderer struct {
	VideoID   string      `json:"videoId"`
	Title     youtubeText `json:"title"`
	Thumbnail struct {
		Thumbnails []struct {
			URL string `json:"url"`
		} `json:"thumbnails"`
	} `json:"thumbnail"`
}

func parseSearchVideosPage(body []byte, limit int) ([]search.Result, error) {
	initialData, err := extractYTInitialData(body)
	if err != nil {
		return nil, err
	}

	results := make([]search.Result, 0, limit)
	seen := make(map[string]struct{}, limit)
	needle := []byte(`"videoRenderer"`)

	for offset := 0; offset < len(initialData) && len(results) < limit; {
		match := bytes.Index(initialData[offset:], needle)
		if match < 0 {
			break
		}
		match += offset
		objectStart := bytes.IndexByte(initialData[match+len(needle):], '{')
		if objectStart < 0 {
			break
		}
		objectStart += match + len(needle)

		object, end, err := extractJSONObject(initialData, objectStart)
		if err != nil {
			offset = objectStart + 1
			continue
		}
		offset = end

		var renderer youtubeVideoRenderer
		if err := json.Unmarshal(object, &renderer); err != nil {
			continue
		}
		if !validYouTubeVideoID(renderer.VideoID) {
			continue
		}
		if _, exists := seen[renderer.VideoID]; exists {
			continue
		}

		title := renderer.Title.String()
		if title == "" {
			continue
		}
		seen[renderer.VideoID] = struct{}{}
		results = append(results, search.Result{
			ID:        renderer.VideoID,
			Title:     title,
			Thumbnail: renderer.thumbnailURL(),
			URL:       "https://www.youtube.com/watch?v=" + renderer.VideoID,
		})
	}

	return results, nil
}

func (renderer youtubeVideoRenderer) thumbnailURL() string {
	for i := len(renderer.Thumbnail.Thumbnails) - 1; i >= 0; i-- {
		thumbnail := strings.TrimSpace(renderer.Thumbnail.Thumbnails[i].URL)
		if strings.HasPrefix(thumbnail, "//") {
			return "https:" + thumbnail
		}
		if strings.HasPrefix(thumbnail, "https://") {
			return thumbnail
		}
	}
	return fmt.Sprintf("https://i.ytimg.com/vi/%s/hqdefault.jpg", renderer.VideoID)
}

func validYouTubeVideoID(id string) bool {
	if len(id) != 11 {
		return false
	}
	for _, char := range id {
		if (char < 'a' || char > 'z') && (char < 'A' || char > 'Z') &&
			(char < '0' || char > '9') && char != '-' && char != '_' {
			return false
		}
	}
	return true
}

func extractYTInitialData(body []byte) ([]byte, error) {
	for _, match := range initialDataAssignment.FindAllIndex(body, -1) {
		var object json.RawMessage
		decoder := json.NewDecoder(bytes.NewReader(body[match[1]-1:]))
		if err := decoder.Decode(&object); err == nil {
			return object, nil
		}
	}

	return nil, errors.New("could not find valid ytInitialData")
}

func extractJSONObject(data []byte, start int) ([]byte, int, error) {
	if start < 0 || start >= len(data) || data[start] != '{' {
		return nil, start, errors.New("JSON object does not start with an opening brace")
	}

	depth := 0
	inString := false
	escaped := false
	for index := start; index < len(data); index++ {
		char := data[index]
		if inString {
			if escaped {
				escaped = false
				continue
			}
			if char == '\\' {
				escaped = true
				continue
			}
			if char == '"' {
				inString = false
			}
			continue
		}

		switch char {
		case '"':
			inString = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return data[start : index+1], index + 1, nil
			}
		}
	}

	return nil, len(data), errors.New("unterminated JSON object")
}
