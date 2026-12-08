package resolve

import (
	"sync"
	"time"
)

type playbackSession struct {
	sync.Mutex
	VideoURL   string
	Stream     Stream
	LastAccess time.Time
}

func (session *playbackSession) CanReuseStream(now time.Time) bool {
	return session.Stream.URL != "" && now.Add(time.Minute).Before(session.Stream.ExpiresAt)
}

func (session *playbackSession) ExpiredBefore(cutoff time.Time) bool {
	return session.LastAccess.Before(cutoff)
}
