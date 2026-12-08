package youtube

import (
	"context"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	videoapi "github.com/kkdai/youtube/v2"
	"music-app/internal/application/playback/resolve"
)

type Client struct {
	httpClient        *http.Client
	searchPausedUntil atomic.Int64
}

// Configure the library once before any client uses its process-wide profile.
// The VisionOS profile serves complete audio streams for the public tracks tested.
var configureVideoAPI = sync.OnceFunc(func() {
	videoapi.DefaultClient = videoapi.ClientInfo{
		Name: "VISIONOS", Version: "1.02",
		Key: videoapi.IOSClient.Key, DeviceModel: "RealityDevice17,1",
		UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 15_7_3) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/26.0 Safari/605.1.15",
	}
})

func NewClient() *Client {
	configureVideoAPI()
	return &Client{httpClient: &http.Client{Timeout: 15 * time.Second}}
}

func ValidateVideoURL(value string) error {
	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme != "https" {
		return errors.New("invalid YouTube video URL")
	}
	switch strings.ToLower(parsed.Hostname()) {
	case "youtube.com", "www.youtube.com", "music.youtube.com", "youtu.be":
		return nil
	default:
		return errors.New("video URL is not from YouTube")
	}
}

func (client *Client) Resolve(ctx context.Context, videoURL string) (resolve.Stream, error) {
	return client.resolve(ctx, videoURL, []string{"audio/mp4", "audio/webm"})
}

func (client *Client) resolve(ctx context.Context, videoURL string, preferredTypes []string) (resolve.Stream, error) {
	if err := ValidateVideoURL(videoURL); err != nil {
		return resolve.Stream{}, err
	}
	// The library client holds mutable request state, so each resolution owns one.
	videoClient := videoapi.Client{HTTPClient: client.httpClient}
	video, err := videoClient.GetVideoContext(ctx, videoURL)
	if err != nil {
		return resolve.Stream{}, fmt.Errorf("loading YouTube video: %w", err)
	}

	format, err := selectAudioFormat(video.Formats, preferredTypes)
	if err != nil {
		return resolve.Stream{}, err
	}
	address, err := videoClient.GetStreamURLContext(ctx, video, &format)
	if err != nil {
		return resolve.Stream{}, fmt.Errorf("resolving YouTube audio: %w", err)
	}

	streamURL, err := url.Parse(address)
	if err != nil || streamURL.Scheme != "https" || streamURL.Hostname() == "" {
		return resolve.Stream{}, errors.New("YouTube returned an invalid stream URL")
	}
	contentType, parameters, _ := mime.ParseMediaType(format.MimeType)
	expiresAt := time.Now().Add(5 * time.Minute)
	if unix, err := strconv.ParseInt(streamURL.Query().Get("expire"), 10, 64); err == nil {
		expiresAt = time.Unix(unix, 0)
	}
	return resolve.Stream{
		URL: address, ContentLength: format.ContentLength, MimeType: contentType, FormatID: strconv.Itoa(format.ItagNo),
		Codec: parameters["codecs"], ExpiresAt: expiresAt,
		Headers: map[string]string{"User-Agent": videoapi.DefaultClient.UserAgent, "Origin": "https://youtube.com", "Sec-Fetch-Mode": "navigate"},
	}, nil
}

func selectAudioFormat(formats videoapi.FormatList, preferredTypes []string) (videoapi.Format, error) {
	for _, preferred := range preferredTypes {
		var best *videoapi.Format
		for i := range formats {
			format := &formats[i]
			contentType, _, err := mime.ParseMediaType(format.MimeType)
			if err != nil || contentType != preferred || format.AudioChannels == 0 {
				continue
			}
			if best == nil || format.Bitrate > best.Bitrate {
				best = format
			}
		}
		if best != nil {
			return *best, nil
		}
	}
	return videoapi.Format{}, errors.New("no supported YouTube audio format found")
}
