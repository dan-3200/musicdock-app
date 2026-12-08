package resolve

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"sync"
	"time"
)

const sessionLifetime = 30 * time.Minute
const maxSessions = 100
const resolveTimeout = 20 * time.Second

type Manager struct {
	client   Resolver
	validate func(string) error
	mu       sync.Mutex
	sessions map[string]*playbackSession
	now      func() time.Time
}

func New(client Resolver, validate func(string) error) *Manager {
	return &Manager{client: client, validate: validate, sessions: make(map[string]*playbackSession), now: time.Now}
}
func (engine *Manager) Resolve(ctx context.Context, input Input) (Stream, bool, error) {
	session := engine.session(input.Token)
	if session == nil {
		return Stream{}, false, nil
	}
	stream, err := engine.resolve(ctx, session, input.Force)
	return stream, true, err
}

func (engine *Manager) Prepare(videoURL string) (string, error) {
	if err := engine.validate(videoURL); err != nil {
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
	engine.sessions[token] = &playbackSession{VideoURL: videoURL, LastAccess: engine.now()}
	return token, nil
}

func (engine *Manager) resolve(ctx context.Context, session *playbackSession, force bool) (Stream, error) {
	session.Lock()
	defer session.Unlock()
	if !force && session.CanReuseStream(engine.now()) {
		return session.Stream, nil
	}
	resolveContext, cancel := context.WithTimeout(ctx, resolveTimeout)
	defer cancel()
	stream, err := engine.client.Resolve(resolveContext, session.VideoURL)
	if err != nil {
		return Stream{}, err
	}
	session.Stream = stream
	return stream, nil
}

func (engine *Manager) session(token string) *playbackSession {
	engine.mu.Lock()
	defer engine.mu.Unlock()
	engine.cleanupLocked()
	session := engine.sessions[token]
	if session != nil {
		session.LastAccess = engine.now()
	}
	return session
}

func (engine *Manager) cleanupLocked() {
	cutoff := engine.now().Add(-sessionLifetime)
	for token, session := range engine.sessions {
		if session.ExpiredBefore(cutoff) {
			delete(engine.sessions, token)
		}
	}
}

func (engine *Manager) removeOldestLocked() {
	var oldestToken string
	var oldestTime time.Time
	for token, session := range engine.sessions {
		if oldestToken == "" || session.LastAccess.Before(oldestTime) {
			oldestToken = token
			oldestTime = session.LastAccess
		}
	}
	delete(engine.sessions, oldestToken)
}
