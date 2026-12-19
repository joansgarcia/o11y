//go:build unix

package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/joansgarcia/o11y/core/apis"
)

const timeout = 5 * time.Second

func TestPreparedDirectoryAcceptsTheLoad(t *testing.T) {
	dir := t.TempDir()
	key, err := prepare(dir)
	if err != nil {
		t.Fatalf("prepare: %v", err)
	}
	s := apis.NewServer(apis.Config{Addr: "127.0.0.1:0", DataDir: dir, ShutdownTimeout: timeout})
	if err := s.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		_ = s.Shutdown(ctx)
	})

	req, err := newRequest(t.Context(), "http://"+s.Addr()+ingestPath, key, buildBodies(2048)())
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	res, err := (&http.Client{Timeout: timeout}).Do(req)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = res.Body.Close() }()
	body, _ := io.ReadAll(res.Body)

	if res.StatusCode != http.StatusAccepted || !bytes.Contains(body, []byte(`"accepted":1`)) {
		t.Errorf("response = %d %s, want 202", res.StatusCode, body)
	}
}
