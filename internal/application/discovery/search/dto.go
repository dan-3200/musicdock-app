package search

type VideoResult struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Thumbnail string `json:"thumbnail"`
	Url       string `json:"url"`
}

type Result struct {
	ID        string
	Title     string
	Thumbnail string
	URL       string
}
