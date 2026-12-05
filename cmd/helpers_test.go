package cmd_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/joansgarcia/trace/cmd"
	"github.com/joansgarcia/trace/core"
	"github.com/joansgarcia/trace/migrations"
)

type result struct {
	Stdout string
	Stderr string
	Code   int
}

type listenWriter struct {
	output    bytes.Buffer
	listened  bool
	listening func()
}

func (w *listenWriter) Write(p []byte) (int, error) {
	if bytes.Contains(p, []byte("http server listening")) {
		w.listened = true
		w.listening()
	}
	return w.output.Write(p)
}

// execute runs a command that returns on its own, as main does, and returns
// its output and exit code.
func execute(t *testing.T, args ...string) result {
	t.Helper()

	return executeWithInput(t, "", args...)
}

func executeWithInput(t *testing.T, stdin string, args ...string) result {
	t.Helper()

	var stdout, stderr bytes.Buffer
	root := cmd.NewRoot("test")
	root.SetIn(strings.NewReader(stdin))
	root.SetOut(&stdout)
	root.SetErr(&stderr)
	root.SetArgs(args)

	code := cmd.Execute(t.Context(), root)

	return result{Stdout: stdout.String(), Stderr: stderr.String(), Code: code}
}

// migrateTo leaves ingest.db and data.db of dir at the given versions of the
// binary's schema, as an earlier binary would.
func migrateTo(t *testing.T, dir string, ingest, data int) {
	t.Helper()

	schema := loadSchema(t)
	s, err := core.Open(dir)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	err = migrations.Apply(t.Context(), s, &migrations.Schema{
		Ingest: schema.Ingest[:ingest],
		Data:   schema.Data[:data],
	})
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("close database: %v", err)
	}
}

// setVersion leaves data.db of dir at version, as a later binary would.
func setVersion(t *testing.T, dir string, version int) {
	t.Helper()

	s, err := core.Open(dir)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	if _, err := s.Data.Write.Exec(fmt.Sprintf("PRAGMA user_version = %d", version)); err != nil {
		t.Fatalf("set data.db version: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("close database: %v", err)
	}
}

// holdDir opens dir until the test ends, as a running server does.
func holdDir(t *testing.T, dir string) {
	t.Helper()

	s, err := core.Open(dir)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})
}

func loadSchema(t *testing.T) *migrations.Schema {
	t.Helper()

	schema, err := migrations.Load(migrations.Files)
	if err != nil {
		t.Fatalf("load migrations: %v", err)
	}
	return schema
}

func assertSuccess(t *testing.T, res result) {
	t.Helper()

	if res.Code != 0 {
		t.Fatalf("code = %d, want 0; stderr:\n%s", res.Code, res.Stderr)
	}
}

func assertFailure(t *testing.T, res result, want string) {
	t.Helper()

	if res.Code != 1 {
		t.Errorf("code = %d, want 1", res.Code)
	}
	if !strings.Contains(res.Stderr, want) {
		t.Errorf("stderr = %q, want one containing %q", res.Stderr, want)
	}
}

// serve runs the server on dir until it listens, then stops it.
func serve(t *testing.T, dir string) string {
	t.Helper()

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	stdout := &listenWriter{listening: cancel}
	root := cmd.NewRoot("test")
	root.SetOut(stdout)
	root.SetErr(stdout)
	root.SetArgs([]string{"serve", "--http=127.0.0.1:0", "--dir=" + dir})

	code := cmd.Execute(ctx, root)

	if code != 0 || !stdout.listened {
		t.Fatalf("serve: code = %d, listened = %t; output:\n%s", code, stdout.listened, stdout.output.String())
	}
	return stdout.output.String()
}

func decodeJSON(t *testing.T, res result, v any) {
	t.Helper()

	if err := json.Unmarshal([]byte(res.Stdout), v); err != nil {
		t.Fatalf("decode %q: %v", res.Stdout, err)
	}
}
