package youtube

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func (client *Client) Download(ctx context.Context, videoURL, destination string) error {
	if strings.TrimSpace(destination) == "" {
		return errors.New("download destination is empty")
	}
	stream, err := client.resolve(ctx, videoURL, []string{"audio/mp4"})
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, stream.URL, nil)
	if err != nil {
		return err
	}
	for key, value := range stream.Headers {
		request.Header.Set(key, value)
	}
	// Media transfers use the caller's context, rather than the metadata timeout.
	response, err := OpenAudio(ctx, http.DefaultClient, request, stream.ContentLength)
	if err != nil {
		return fmt.Errorf("downloading YouTube audio: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("downloading YouTube audio: %s", response.Status)
	}
	return saveAudio(response.Body, destination)
}

func saveAudio(source io.Reader, destination string) error {
	file, err := os.CreateTemp(filepath.Dir(destination), ".musicdock-audio-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(file.Name()) }()
	size, copyErr := io.Copy(file, source)
	if err := errors.Join(copyErr, file.Close()); err != nil {
		return err
	}
	if size == 0 {
		return errors.New("YouTube returned empty audio")
	}
	return os.Rename(file.Name(), destination)
}
