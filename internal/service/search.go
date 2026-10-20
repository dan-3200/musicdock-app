package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"music-app/internal/ytdlp"
)

const (
	searchRequestTimeout       = 20 * time.Second
	maxSuggestionResponseBytes = 1 << 20
	maxVideoResults            = 20
	maxSearchSuggestions       = 8
)

var searchHTTPClient = &http.Client{
	Timeout: 10 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

type VideoResult struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Thumbnail string `json:"thumbnail"`
	Url       string `json:"url"`
}

func SearchVideos(client *ytdlp.Client, query string) ([]VideoResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), searchRequestTimeout)
	defer cancel()

	results, err := client.Search(ctx, query, maxVideoResults)
	if err != nil {
		return nil, err
	}
	videos := make([]VideoResult, 0, len(results))
	for _, result := range results {
		videos = append(videos, VideoResult{
			ID:        result.ID,
			Title:     result.Title,
			Thumbnail: result.Thumbnail,
			Url:       result.URL,
		})
	}
	return videos, nil
}

func GetSearchSuggestions(query string) ([]string, error) {
	query = normalizeSearchQuery(query)
	if query == "" {
		return []string{}, nil
	}

	endpoint, err := url.Parse("https://suggestqueries.google.com/complete/search")
	if err != nil {
		return nil, err
	}
	params := endpoint.Query()
	params.Set("client", "firefox")
	params.Set("ds", "yt")
	params.Set("hl", "pt-BR")
	params.Set("q", query)
	endpoint.RawQuery = params.Encode()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 MusicDock/1.0")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Accept-Language", "pt-BR,pt;q=0.9,en;q=0.7")

	resp, err := searchHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("loading search suggestions: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("search suggestions returned %s", resp.Status)
	}
	body, err := readLimitedBody(resp.Body, maxSuggestionResponseBytes)
	if err != nil {
		return nil, fmt.Errorf("reading search suggestions: %w", err)
	}
	return parseSearchSuggestions(body, query)
}

func normalizeSearchQuery(query string) string {
	return strings.Join(strings.Fields(query), " ")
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

func parseSearchSuggestions(body []byte, query string) ([]string, error) {
	var envelope []json.RawMessage
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("decoding search suggestions: %w", err)
	}
	if len(envelope) < 2 {
		return []string{}, nil
	}

	var candidates []string
	if err := json.Unmarshal(envelope[1], &candidates); err != nil {
		return nil, fmt.Errorf("decoding suggestion list: %w", err)
	}

	capacity := min(len(candidates), maxSearchSuggestions)
	suggestions := make([]string, 0, capacity)
	seen := make(map[string]struct{}, len(candidates))
	normalizedQuery := strings.ToLower(normalizeSearchQuery(query))
	for _, candidate := range candidates {
		candidate = normalizeSearchQuery(candidate)
		key := strings.ToLower(candidate)
		if candidate == "" || key == normalizedQuery {
			continue
		}
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		suggestions = append(suggestions, candidate)
		if len(suggestions) == maxSearchSuggestions {
			break
		}
	}
	return suggestions, nil
}
