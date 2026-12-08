package mediahttp

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"music-app/internal/application/discovery/search"
	session "music-app/internal/application/playback/resolve"
	"music-app/internal/infrastructure/youtube"
)

var errUnknownSession = errors.New("unknown media session")

const (
	mediaRoutePrefix = "/media/"
)

type MediaClient interface {
	session.Resolver
	search.Searcher
	Download(context.Context, string, string) error
}

type Engine struct {
	client     MediaClient
	httpClient *http.Client
	sessions   *session.Manager
}

func NewEngine(client MediaClient) *Engine {
	return &Engine{
		client: client,
		httpClient: &http.Client{Transport: &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			DialContext:           (&net.Dialer{Timeout: 10 * time.Second}).DialContext,
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: 15 * time.Second,
			IdleConnTimeout:       90 * time.Second,
		}},
		sessions: session.New(client, youtube.ValidateVideoURL),
	}
}

func (engine *Engine) Client() MediaClient {
	return engine.client
}

func (engine *Engine) Prepare(videoURL string) (string, error) {
	token, err := engine.sessions.Prepare(videoURL)
	if err != nil {
		return "", err
	}
	return mediaRoutePrefix + token, nil
}

func (engine *Engine) Download(ctx context.Context, videoURL, destination string) error {
	return engine.client.Download(ctx, videoURL, destination)
}

func (engine *Engine) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if strings.HasPrefix(request.URL.Path, mediaRoutePrefix) {
			engine.ServeHTTP(writer, request)
			return
		}
		next.ServeHTTP(writer, request)
	})
}

func (engine *Engine) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	token := strings.TrimPrefix(request.URL.Path, mediaRoutePrefix)
	if token == "" || strings.Contains(token, "/") {
		http.NotFound(writer, request)
		return
	}

	response, stream, err := engine.openUpstream(request, token, false)
	if err != nil {
		if errors.Is(err, errUnknownSession) {
			http.NotFound(writer, request)
			return
		}
		http.Error(writer, "audio unavailable", http.StatusBadGateway)
		return
	}
	if response.StatusCode == http.StatusForbidden || response.StatusCode == http.StatusGone {
		_ = response.Body.Close()
		response, stream, err = engine.openUpstream(request, token, true)
		if err != nil {
			http.Error(writer, "audio unavailable", http.StatusBadGateway)
			return
		}
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode == http.StatusRequestedRangeNotSatisfiable {
		copyResponseHeader(writer.Header(), response.Header, "Content-Range")
		writer.Header().Set("Cache-Control", "no-store")
		writer.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
		return
	}
	if response.StatusCode != http.StatusOK && response.StatusCode != http.StatusPartialContent {
		http.Error(writer, "upstream audio unavailable", http.StatusBadGateway)
		return
	}

	copyResponseHeader(writer.Header(), response.Header, "Content-Type")
	copyResponseHeader(writer.Header(), response.Header, "Content-Length")
	copyResponseHeader(writer.Header(), response.Header, "Content-Range")
	copyResponseHeader(writer.Header(), response.Header, "Accept-Ranges")
	copyResponseHeader(writer.Header(), response.Header, "ETag")
	if writer.Header().Get("Content-Type") == "" {
		writer.Header().Set("Content-Type", stream.MimeType)
	}
	writer.Header().Set("Cache-Control", "no-store")
	writer.WriteHeader(response.StatusCode)
	if request.Method == http.MethodHead {
		return
	}
	_, _ = io.Copy(writer, response.Body)
}

func (engine *Engine) openUpstream(request *http.Request, token string, force bool) (*http.Response, session.Stream, error) {
	stream, found, err := engine.sessions.Resolve(request.Context(), session.Input{Token: token, Force: force})
	if !found {
		return nil, session.Stream{}, errUnknownSession
	}
	if err != nil {
		return nil, session.Stream{}, err
	}
	upstream, err := http.NewRequestWithContext(request.Context(), request.Method, stream.URL, nil)
	if err != nil {
		return nil, session.Stream{}, err
	}
	for name, value := range stream.Headers {
		if !blockedRequestHeader(name) {
			upstream.Header.Set(name, value)
		}
	}
	if rangeHeader := request.Header.Get("Range"); rangeHeader != "" {
		upstream.Header.Set("Range", rangeHeader)
	}
	if ifRange := request.Header.Get("If-Range"); ifRange != "" {
		upstream.Header.Set("If-Range", ifRange)
	}
	response, err := youtube.OpenAudio(request.Context(), engine.httpClient, upstream, stream.ContentLength)
	return response, stream, err
}

func blockedRequestHeader(name string) bool {
	switch strings.ToLower(name) {
	case "host", "content-length", "range", "if-range", "connection":
		return true
	default:
		return false
	}
}

func copyResponseHeader(destination, source http.Header, name string) {
	if value := source.Get(name); value != "" {
		destination.Set(name, value)
	}
}
