package adapters

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPSourceLimit(t *testing.T) {
	src := NewHTTPSource("/in")
	srv := httptest.NewServer(src.Handler())
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/in", "application/octet-stream", bytes.NewReader([]byte("valid")))
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("valid request: expected 202, got %d", resp.StatusCode)
	}
	if len(src.ch) != 1 {
		t.Fatalf("valid request not enqueued: queue len = %d", len(src.ch))
	}

	resp, err = http.Post(srv.URL+"/in", "application/octet-stream", bytes.NewReader(bytes.Repeat([]byte("x"), 11<<20))) // 11 MiB > 10 MiB
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized: expected 413, got %d", resp.StatusCode)
	}
	if len(src.ch) != 1 {
		t.Fatalf("oversized request enqueued: queue len = %d", len(src.ch))
	}
}
