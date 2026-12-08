package youtube

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

const mediaChunkSize = 256 << 10

// OpenAudio streams a known-size resource using bounded upstream requests.
// YouTube can reject whole-resource and open-ended requests to its audio CDN.
func OpenAudio(ctx context.Context, client *http.Client, request *http.Request, size int64) (*http.Response, error) {
	if size <= 0 {
		return client.Do(request.WithContext(ctx))
	}
	rangeHeader := request.Header.Get("Range")
	if request.Header.Get("If-Range") != "" {
		// The resolved stream has no validator to match against If-Range.
		rangeHeader = ""
	}
	start, end, ok := audioRange(rangeHeader, size)
	if !ok {
		headers := make(http.Header)
		headers.Set("Content-Range", fmt.Sprintf("bytes */%d", size))
		return &http.Response{StatusCode: http.StatusRequestedRangeNotSatisfiable, Header: headers, Body: http.NoBody}, nil
	}

	body := &audioBody{client: client, request: request.WithContext(ctx), position: start, end: end, size: size}
	response, err := body.openNext(ctx)
	if err != nil || response.StatusCode != http.StatusPartialContent {
		return response, err
	}

	response.Header.Set("Accept-Ranges", "bytes")
	response.Header.Set("Content-Length", strconv.FormatInt(end-start+1, 10))
	response.ContentLength = end - start + 1
	response.Body = body
	if rangeHeader == "" {
		response.StatusCode = http.StatusOK
		response.Status = "200 OK"
		response.Header.Del("Content-Range")
	} else {
		response.Header.Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, size))
	}
	if request.Method == http.MethodHead {
		_ = body.Close()
		response.Body = http.NoBody
	}
	return response, nil
}

func audioRange(header string, size int64) (start, end int64, ok bool) {
	if header == "" {
		return 0, size - 1, true
	}
	value, ok := strings.CutPrefix(header, "bytes=")
	if !ok {
		return 0, 0, false
	}
	first, last, ok := strings.Cut(value, "-")
	if !ok {
		return 0, 0, false
	}
	if first == "" {
		length, err := strconv.ParseInt(last, 10, 64)
		if err != nil || length <= 0 {
			return 0, 0, false
		}
		return size - min(length, size), size - 1, true
	}
	start, err := strconv.ParseInt(first, 10, 64)
	if err != nil || start < 0 || start >= size {
		return 0, 0, false
	}
	if last == "" {
		return start, size - 1, true
	}
	end, err = strconv.ParseInt(last, 10, 64)
	return start, min(end, size-1), err == nil && end >= start
}

type audioBody struct {
	client   *http.Client
	request  *http.Request
	position int64
	end      int64
	size     int64
	chunk    io.ReadCloser
	left     int64
}

func (body *audioBody) openNext(ctx context.Context) (*http.Response, error) {
	end := body.position + min(body.end-body.position, mediaChunkSize-1)
	req := body.request.Clone(ctx)
	req.Method = http.MethodGet
	req.Header.Del("If-Range")
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", body.position, end))
	response, err := body.client.Do(req)
	if err != nil || response.StatusCode != http.StatusPartialContent {
		return response, err
	}
	expected := fmt.Sprintf("bytes %d-%d/%d", body.position, end, body.size)
	if response.Header.Get("Content-Range") != expected {
		_ = response.Body.Close()
		return nil, fmt.Errorf("unexpected YouTube audio range, expected %s", expected)
	}
	body.chunk = response.Body
	body.left = end - body.position + 1
	return response, nil
}

func (body *audioBody) Read(buffer []byte) (int, error) {
	if len(buffer) == 0 {
		return 0, nil
	}
	if body.position > body.end {
		return 0, io.EOF
	}
	if body.chunk == nil {
		response, err := body.openNext(body.request.Context())
		if err != nil {
			return 0, err
		}
		if response.StatusCode != http.StatusPartialContent {
			_ = response.Body.Close()
			return 0, fmt.Errorf("loading YouTube audio at byte %d: %s", body.position, response.Status)
		}
	}
	n, err := body.chunk.Read(buffer[:min(int64(len(buffer)), body.left)])
	body.position += int64(n)
	body.left -= int64(n)
	if body.left == 0 {
		_ = body.Close()
		if err == io.EOF {
			return n, nil
		}
	}
	if err == io.EOF {
		return n, io.ErrUnexpectedEOF
	}
	return n, err
}

func (body *audioBody) Close() error {
	if body.chunk == nil {
		return nil
	}
	err := body.chunk.Close()
	body.chunk = nil
	return err
}
