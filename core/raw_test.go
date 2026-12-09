package core_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/joansgarcia/o11y/core"
)

const valid = `{"event_id":"0190b7a4-7c1e-7000-8000-000000000001","timestamp":"2026-11-27T10:00:00.000Z","platform":"javascript","sdk":{"name":"o11y-js","version":"0.1.0"},"exceptions":[{"type":"TypeError"}]}`

const protocolDir = "../docs/raw"

type schemaFixture struct {
	Body any
	// BeyondSchema explains why the schema cannot reject an invalid body.
	BeyondSchema string
}

func TestDecodeBatchAppliesDefaults(t *testing.T) {
	events, err := core.DecodeBatch([]byte(`{"events":[` + valid + `]}`))
	if err != nil {
		t.Fatalf("decode batch: %v", err)
	}

	if got := events[0].Level; got != core.LevelError {
		t.Errorf("level = %q, want %q", got, core.LevelError)
	}
	if got := events[0].Environment; got != "production" {
		t.Errorf("environment = %q, want %q", got, "production")
	}
}

func TestDecodeBatchKeepsTheTimestampAsSent(t *testing.T) {
	sent := `{"event_id":"0190b7a4-7c1e-7000-8000-000000000001","timestamp":"2026-11-27T10:00:00.100+00:00","platform":"javascript","sdk":{"name":"o11y-js","version":"0.1.0"},"exceptions":[{"type":"TypeError"}]}`

	events, err := core.DecodeBatch([]byte(`{"events":[` + sent + `]}`))
	if err != nil {
		t.Fatalf("decode batch: %v", err)
	}

	encoded, err := json.Marshal(events[0])
	if err != nil {
		t.Fatalf("encode Event: %v", err)
	}
	if want := `"timestamp":"2026-11-27T10:00:00.100+00:00"`; !strings.Contains(string(encoded), want) {
		t.Errorf("encoded Event = %s, want it to hold %s", encoded, want)
	}
}

func TestValidFixturesMatchTheSchema(t *testing.T) {
	batch := compileBatch(t)

	for name, f := range loadSchemaFixtures(t, "valid") {
		t.Run(name, func(t *testing.T) {
			if err := batch.Validate(f.Body); err != nil {
				t.Errorf("body breaks the schema: %v", err)
			}
		})
	}
}

func TestInvalidFixturesBreakTheSchema(t *testing.T) {
	batch := compileBatch(t)

	for name, f := range loadSchemaFixtures(t, "invalid") {
		t.Run(name, func(t *testing.T) {
			if f.BeyondSchema != "" {
				t.Skip(f.BeyondSchema)
			}
			if err := batch.Validate(f.Body); err == nil {
				t.Error("body matches the schema, want it to break it")
			}
		})
	}
}

func compileBatch(t *testing.T) *jsonschema.Schema {
	t.Helper()

	path, err := filepath.Abs(filepath.Join(protocolDir, "event.schema.json"))
	if err != nil {
		t.Fatalf("resolve schema path: %v", err)
	}
	schema, err := jsonschema.NewCompiler().Compile(path + "#/$defs/batch")
	if err != nil {
		t.Fatalf("compile schema: %v", err)
	}
	return schema
}

func loadSchemaFixtures(t *testing.T, kind string) map[string]schemaFixture {
	t.Helper()

	paths, err := filepath.Glob(filepath.Join(protocolDir, "fixtures", kind, "*.json"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("find %s fixtures: %v", kind, err)
	}
	fixtures := make(map[string]schemaFixture, len(paths))
	for _, path := range paths {
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read fixture: %v", err)
		}
		var raw struct {
			Body         json.RawMessage `json:"body"`
			BeyondSchema string          `json:"beyond_schema"`
		}
		if err := json.Unmarshal(content, &raw); err != nil {
			t.Fatalf("decode fixture %s: %v", path, err)
		}
		body, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw.Body))
		if err != nil {
			t.Fatalf("decode body of %s: %v", path, err)
		}
		name := strings.TrimSuffix(filepath.Base(path), ".json")
		fixtures[name] = schemaFixture{Body: body, BeyondSchema: raw.BeyondSchema}
	}
	return fixtures
}
