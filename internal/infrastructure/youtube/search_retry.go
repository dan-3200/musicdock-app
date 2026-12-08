package youtube

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var errSearchRateLimited = errors.New("YouTube limitou temporariamente a busca")

func searchWasRateLimited(response *http.Response) bool {
	if response.StatusCode == http.StatusTooManyRequests || response.StatusCode == http.StatusForbidden {
		return true
	}
	if response.StatusCode < 300 || response.StatusCode >= 400 {
		return false
	}
	location, err := response.Location()
	if err != nil {
		return false
	}
	return strings.HasPrefix(location.Path, "/sorry/") || location.Path == "/sorry"
}

func (client *Client) pauseSearch(retryAfter string) {
	now := time.Now()
	until := now.Add(time.Minute)
	if seconds, err := strconv.ParseInt(retryAfter, 10, 32); err == nil && seconds > 0 {
		until = now.Add(time.Duration(seconds) * time.Second)
	} else if date, err := http.ParseTime(retryAfter); err == nil && date.After(now) {
		until = date
	}
	deadline := until.UnixNano()
	for previous := client.searchPausedUntil.Load(); deadline > previous; previous = client.searchPausedUntil.Load() {
		if client.searchPausedUntil.CompareAndSwap(previous, deadline) {
			break
		}
	}
}
