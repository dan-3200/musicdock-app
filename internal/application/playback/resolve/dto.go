package resolve

import "time"

type Input struct {
	Token string
	Force bool
}

type Stream struct {
	URL           string
	ContentLength int64
	MimeType      string
	FormatID      string
	Codec         string
	Headers       map[string]string
	ExpiresAt     time.Time
}
