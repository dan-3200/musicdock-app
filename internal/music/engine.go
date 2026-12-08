package music

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"music-app/internal/ytdlp"
)

const (
	mediaRoutePrefix = "/media/"
	sessionLifetime  = 30 * time.Minute
	maxSessions      = 100
	resolveTimeout   = 20 * time.Second
)

type Engine struct {
	client     *ytdlp.Client
	httpClient *http.Client
	mu         sync.Mutex
	sessions   map[string]*mediaSession
	now        func() time.Time
}

type mediaSession struct {
	mu         sync.Mutex
	videoURL   string
	stream     ytdlp.Stream
	lastAccess time.Time
}

func NewEngine(client *ytdlp.Client) *Engine {
	return &Engine{
		client: client,
		httpClient: &http.Client{Transport: &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			DialContext:           (&net.Dialer{Timeout: 10 * time.Second}).DialContext,
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: 15 * time.Second,
			IdleConnTimeout:       90 * time.Second,
		}},
		sessions: make(map[string]*mediaSession),
		now:      time.Now,
	}
}

func (engine *Engine) Client() *ytdlp.Client {
	return engine.client
}

func (engine *Engine) Prepare(videoURL string) (string, error) {
	if err := ytdlp.ValidateVideoURL(videoURL); err != nil {
		return "", err
	}
	tokenBytes := make([]byte, 18)
	if _, err := rand.Read(tokenBytes); err != nil {
		return "", fmt.Errorf("creating media token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(tokenBytes)

	engine.mu.Lock()
	defer engine.mu.Unlock()
	engine.cleanupLocked()
	if len(engine.sessions) >= maxSessions {
		engine.removeOldestLocked()
	}
	engine.sessions[token] = &mediaSession{videoURL: videoURL, lastAccess: engine.now()}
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
	session := engine.session(token)
	if session == nil {
		http.NotFound(writer, request)
		return
	}

	response, stream, err := engine.openUpstream(request, session, false)
	if err != nil {
		http.Error(writer, "audio unavailable", http.StatusBadGateway)
		return
	}
	if response.StatusCode == http.StatusForbidden || response.StatusCode == http.StatusGone {
		response.Body.Close()
		response, stream, err = engine.openUpstream(request, session, true)
		if err != nil {
			http.Error(writer, "audio unavailable", http.StatusBadGateway)
			return
		}
	}
	defer response.Body.Close()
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

func (engine *Engine) openUpstream(request *http.Request, session *mediaSession, force bool) (*http.Response, ytdlp.Stream, error) {
	stream, err := engine.resolve(request.Context(), session, force)
	if err != nil {
		return nil, ytdlp.Stream{}, err
	}
	upstream, err := http.NewRequestWithContext(request.Context(), request.Method, stream.URL, nil)
	if err != nil {
		return nil, ytdlp.Stream{}, err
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
	response, err := engine.httpClient.Do(upstream)
	return response, stream, err
}

func (engine *Engine) resolve(ctx context.Context, session *mediaSession, force bool) (ytdlp.Stream, error) {
	session.mu.Lock()
	defer session.mu.Unlock()
	if !force && session.stream.URL != "" && engine.now().Add(time.Minute).Before(session.stream.ExpiresAt) {
		return session.stream, nil
	}
	resolveContext, cancel := context.WithTimeout(ctx, resolveTimeout)
	defer cancel()
	stream, err := engine.client.Resolve(resolveContext, session.videoURL)
	if err != nil {
		return ytdlp.Stream{}, err
	}
	session.stream = stream
	return stream, nil
}

func (engine *Engine) session(token string) *mediaSession {
	engine.mu.Lock()
	defer engine.mu.Unlock()
	engine.cleanupLocked()
	session := engine.sessions[token]
	if session != nil {
		session.lastAccess = engine.now()
	}
	return session
}

func (engine *Engine) cleanupLocked() {
	cutoff := engine.now().Add(-sessionLifetime)
	for token, session := range engine.sessions {
		if session.lastAccess.Before(cutoff) {
			delete(engine.sessions, token)
		}
	}
}

func (engine *Engine) removeOldestLocked() {
	var oldestToken string
	var oldestTime time.Time
	for token, session := range engine.sessions {
		if oldestToken == "" || session.lastAccess.Before(oldestTime) {
			oldestToken = token
			oldestTime = session.lastAccess
		}
	}
	delete(engine.sessions, oldestToken)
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
