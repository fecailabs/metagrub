package crawl

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGetRejectsBodyOverSizeCap(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(make([]byte, 128))
	}))
	defer srv.Close()
	client := NewClient(5 * time.Second)
	_, _, err := Get(client, srv.URL+"/big.bin", 16)
	if err == nil || !errors.Is(err, ErrTooLarge) {
		t.Fatalf("Get over cap err = %v, want ErrTooLarge", err)
	}
}

func TestGetRejectsContentLengthHeaderOverCapBeforeDownload(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "999999")
		w.(http.Flusher).Flush()
	}))
	defer srv.Close()
	client := NewClient(5 * time.Second)
	_, _, err := Get(client, srv.URL+"/huge.bin", 16)
	if err == nil || !errors.Is(err, ErrTooLarge) {
		t.Fatalf("Get with huge header err = %v, want ErrTooLarge", err)
	}
}

func TestGetRejectsNonOKStatus(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	client := NewClient(5 * time.Second)
	_, _, err := Get(client, srv.URL+"/missing.pdf", 1024)
	if err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("Get 404 err = %v, want status error", err)
	}
}

func TestGetFollowsRedirectAndReportsFinalURL(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/start", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/final.pdf", http.StatusFound)
	})
	mux.HandleFunc("/final.pdf", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("%PDF-1.4"))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	client := NewClient(5 * time.Second)
	body, finalURL, err := Get(client, srv.URL+"/start", 1024)
	if err != nil {
		t.Fatalf("Get redirect: %v", err)
	}
	if string(body) != "%PDF-1.4" {
		t.Fatalf("body = %q, want pdf header", body)
	}
	if finalURL != srv.URL+"/final.pdf" {
		t.Fatalf("finalURL = %q, want %s", finalURL, srv.URL+"/final.pdf")
	}
}
