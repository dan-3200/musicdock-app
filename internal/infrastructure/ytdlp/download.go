package ytdlp

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

func (client *Client) Download(ctx context.Context, videoURL, destination string) error {
	if err := ValidateVideoURL(videoURL); err != nil {
		return err
	}
	if strings.TrimSpace(destination) == "" {
		return errors.New("download destination is empty")
	}
	_, err := client.runner.Run(ctx,
		"--no-playlist",
		"--no-warnings",
		"--no-part",
		"-f", "bestaudio[ext=m4a]",
		"-o", destination,
		videoURL,
	)
	if err != nil {
		return fmt.Errorf("downloading audio with yt-dlp: %w", err)
	}
	return nil
}

func ValidateVideoURL(value string) error {
	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme != "https" {
		return errors.New("invalid YouTube video URL")
	}
	host := strings.ToLower(parsed.Hostname())
	if host != "youtube.com" && host != "www.youtube.com" && host != "music.youtube.com" && host != "youtu.be" {
		return errors.New("video URL is not from YouTube")
	}
	return nil
}

func validVideoID(id string) bool {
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
