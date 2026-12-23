package storage

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestPutObject_PlainUpload checks that an upload reaches Garage as the plain
// bytes, without the SDK's default checksum headers or trailers.
func TestPutObject_PlainUpload(t *testing.T) {
	var gotHeader http.Header
	var gotPath string
	var gotBody []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Clone()
		gotPath = r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
	}))
	defer server.Close()

	t.Setenv("GARAGE_ENDPOINT", server.URL)
	t.Setenv("GARAGE_ACCESS_KEY_ID", "test-key")
	t.Setenv("GARAGE_SECRET_ACCESS_KEY", "test-secret")
	t.Setenv("GARAGE_BUCKET", "test-bucket")

	client, err := NewGarageClient(context.Background())
	if err != nil {
		t.Fatalf("NewGarageClient: %v", err)
	}

	body := []byte("image bytes")
	if err := client.PutObject(context.Background(), "images/a.webp", "image/webp", bytes.NewReader(body), int64(len(body))); err != nil {
		t.Fatalf("PutObject: %v", err)
	}

	if gotPath != "/test-bucket/images/a.webp" {
		t.Errorf("path = %q, want /test-bucket/images/a.webp", gotPath)
	}
	if !bytes.Equal(gotBody, body) {
		t.Errorf("body = %q, want %q", gotBody, body)
	}
	if got := gotHeader.Get("Content-Type"); got != "image/webp" {
		t.Errorf("Content-Type = %q, want image/webp", got)
	}
	for name := range gotHeader {
		lower := strings.ToLower(name)
		if strings.HasPrefix(lower, "x-amz-checksum") || lower == "x-amz-trailer" || lower == "x-amz-sdk-checksum-algorithm" {
			t.Errorf("unexpected checksum header %s: %q", name, gotHeader.Get(name))
		}
	}
}

// Staging and prod have separate buckets, so a missing name must stop the
// service instead of picking one.
func TestNewGarageClient_RequiresBucket(t *testing.T) {
	t.Setenv("GARAGE_ENDPOINT", "http://localhost:3900")
	t.Setenv("GARAGE_ACCESS_KEY_ID", "test-key")
	t.Setenv("GARAGE_SECRET_ACCESS_KEY", "test-secret")
	t.Setenv("GARAGE_BUCKET", "")

	if _, err := NewGarageClient(context.Background()); err == nil {
		t.Fatal("NewGarageClient succeeded without GARAGE_BUCKET, want an error")
	}
}
