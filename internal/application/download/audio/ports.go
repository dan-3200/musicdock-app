package audio

import "context"

type Downloader interface {
	Download(context.Context, string, string) error
}
