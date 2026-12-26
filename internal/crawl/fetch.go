package crawl

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

var ErrTooLarge = errors.New("body exceeds size cap")

func NewClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			DialContext:         (&net.Dialer{Timeout: timeout}).DialContext,
			TLSHandshakeTimeout: timeout,
		},
	}
}

func Get(client *http.Client, link string, maxSize int64) ([]byte, string, error) {
	resp, err := client.Get(link)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("http %s", resp.Status)
	}
	if resp.ContentLength > maxSize {
		return nil, "", fmt.Errorf("%w: content-length %d bytes", ErrTooLarge, resp.ContentLength)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxSize+1))
	if err != nil {
		return nil, "", err
	}
	if int64(len(body)) > maxSize {
		return nil, "", fmt.Errorf("%w: %d bytes", ErrTooLarge, len(body))
	}
	return body, resp.Request.URL.String(), nil
}
