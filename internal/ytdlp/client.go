package ytdlp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	audioFormatSelector = "bestaudio[ext=m4a]/bestaudio[ext=webm]/bestaudio"
	maxCommandOutput    = 16 << 20
)

type Runner interface {
	Run(context.Context, ...string) ([]byte, error)
}

type CommandRunner struct {
	Path string
}

func (runner CommandRunner) Run(ctx context.Context, args ...string) ([]byte, error) {
	command := exec.CommandContext(ctx, runner.Path, args...)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		message := strings.TrimSpace(stderr.String())
		if len(message) > 2048 {
			message = message[len(message)-2048:]
		}
		if message == "" {
			message = err.Error()
		}
		return nil, fmt.Errorf("yt-dlp failed: %s", message)
	}
	if stdout.Len() > maxCommandOutput {
		return nil, errors.New("yt-dlp output exceeded the allowed size")
	}
	return stdout.Bytes(), nil
}

type Client struct {
	runner Runner
}

type SearchResult struct {
	ID        string
	Title     string
	Thumbnail string
	URL       string
}

type Stream struct {
	URL       string
	MimeType  string
	FormatID  string
	Codec     string
	Headers   map[string]string
	ExpiresAt time.Time
}

func NewClient(runner Runner) *Client {
	return &Client{runner: runner}
}

func NewDefaultClient() (*Client, error) {
	path, err := FindExecutable()
	if err != nil {
		return nil, err
	}
	return NewClient(CommandRunner{Path: path}), nil
}

func FindExecutable() (string, error) {
	if configured := strings.TrimSpace(os.Getenv("MUSICDOCK_YTDLP_PATH")); configured != "" {
		if info, err := os.Stat(configured); err == nil && !info.IsDir() {
			return configured, nil
		}
		return "", fmt.Errorf("MUSICDOCK_YTDLP_PATH does not point to a file: %s", configured)
	}

	name := "yt-dlp"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if executable, err := os.Executable(); err == nil {
		directory := filepath.Dir(executable)
		for _, candidate := range []string{
			filepath.Join(directory, name),
			filepath.Join(directory, "Resources", name),
			filepath.Join(filepath.Dir(directory), "Resources", name),
		} {
			if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
				return candidate, nil
			}
		}
	}
	if workingDirectory, err := os.Getwd(); err == nil {
		directory := workingDirectory
		for range 5 {
			for _, candidate := range []string{
				filepath.Join(directory, name),
				filepath.Join(directory, "bin", name),
			} {
				if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
					return candidate, nil
				}
			}
			parent := filepath.Dir(directory)
			if parent == directory {
				break
			}
			directory = parent
		}
	}
	if path, err := exec.LookPath(name); err == nil {
		return path, nil
	}
	return "", errors.New("yt-dlp executable was not found")
}

func (client *Client) Search(ctx context.Context, query string, limit int) ([]SearchResult, error) {
	query = strings.Join(strings.Fields(query), " ")
	if query == "" {
		return []SearchResult{}, nil
	}
	if limit < 1 {
		limit = 1
	}
	output, err := client.runner.Run(ctx,
		"--dump-single-json",
		"--flat-playlist",
		"--playlist-end", strconv.Itoa(limit),
		"--no-warnings",
		fmt.Sprintf("ytsearch%d:%s", limit, query),
	)
	if err != nil {
		return nil, fmt.Errorf("searching with yt-dlp: %w", err)
	}

	var payload struct {
		Entries []struct {
			ID         string
			Title      string
			URL        string
			Thumbnail  string
			Thumbnails []struct {
				URL string
			}
		}
	}
	if err := json.Unmarshal(output, &payload); err != nil {
		return nil, fmt.Errorf("decoding yt-dlp search: %w", err)
	}

	results := make([]SearchResult, 0, min(limit, len(payload.Entries)))
	seen := make(map[string]struct{}, len(payload.Entries))
	for _, entry := range payload.Entries {
		if !validVideoID(entry.ID) || strings.TrimSpace(entry.Title) == "" {
			continue
		}
		if _, exists := seen[entry.ID]; exists {
			continue
		}
		seen[entry.ID] = struct{}{}
		thumbnail := entry.Thumbnail
		if thumbnail == "" && len(entry.Thumbnails) > 0 {
			thumbnail = entry.Thumbnails[len(entry.Thumbnails)-1].URL
		}
		if thumbnail == "" {
			thumbnail = "https://i.ytimg.com/vi/" + entry.ID + "/hqdefault.jpg"
		}
		results = append(results, SearchResult{
			ID:        entry.ID,
			Title:     strings.TrimSpace(entry.Title),
			Thumbnail: thumbnail,
			URL:       "https://www.youtube.com/watch?v=" + entry.ID,
		})
		if len(results) == limit {
			break
		}
	}
	return results, nil
}

func (client *Client) Resolve(ctx context.Context, videoURL string) (Stream, error) {
	if err := ValidateVideoURL(videoURL); err != nil {
		return Stream{}, err
	}
	output, err := client.runner.Run(ctx,
		"--dump-single-json",
		"--no-playlist",
		"--no-warnings",
		"-f", audioFormatSelector,
		videoURL,
	)
	if err != nil {
		return Stream{}, fmt.Errorf("resolving audio with yt-dlp: %w", err)
	}

	var payload struct {
		URL          string
		Ext          string
		Format_id    string
		Acodec       string
		Protocol     string
		Http_headers map[string]string
	}
	if err := json.Unmarshal(output, &payload); err != nil {
		return Stream{}, fmt.Errorf("decoding yt-dlp stream: %w", err)
	}
	streamURL, err := url.Parse(payload.URL)
	if err != nil || streamURL.Scheme != "https" || streamURL.Host == "" {
		return Stream{}, errors.New("yt-dlp returned an invalid stream URL")
	}
	if payload.Acodec == "" || payload.Acodec == "none" {
		return Stream{}, errors.New("yt-dlp selected a format without audio")
	}
	if payload.Protocol != "" && payload.Protocol != "https" && payload.Protocol != "http" {
		return Stream{}, fmt.Errorf("unsupported audio protocol: %s", payload.Protocol)
	}

	mimeType := map[string]string{"m4a": "audio/mp4", "mp4": "audio/mp4", "webm": "audio/webm"}[payload.Ext]
	if mimeType == "" {
		return Stream{}, fmt.Errorf("unsupported audio container: %s", payload.Ext)
	}
	expiresAt := time.Now().Add(5 * time.Minute)
	if rawExpiry := streamURL.Query().Get("expire"); rawExpiry != "" {
		if unix, parseErr := strconv.ParseInt(rawExpiry, 10, 64); parseErr == nil {
			expiresAt = time.Unix(unix, 0)
		}
	}
	return Stream{
		URL:       payload.URL,
		MimeType:  mimeType,
		FormatID:  payload.Format_id,
		Codec:     payload.Acodec,
		Headers:   payload.Http_headers,
		ExpiresAt: expiresAt,
	}, nil
}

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
