package search

import (
	"context"
	"time"
)

const searchRequestTimeout = 20 * time.Second
const maxVideoResults = 20

func SearchVideos(client Searcher, query string) ([]VideoResult, error) {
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
