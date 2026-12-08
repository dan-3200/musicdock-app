package audio

import "context"

func Execute(ctx context.Context, downloader Downloader, input Input) error {
	return downloader.Download(ctx, input.URL, input.Destination)
}
