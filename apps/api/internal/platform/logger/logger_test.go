package logger

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestNew_ProductionWritesJSONAtInfoLevel(t *testing.T) {
	var out bytes.Buffer
	log := New(&out, true)

	log.Debug("hidden")
	log.Error("boom", "path", "decks")

	var line map[string]any
	if err := json.Unmarshal(out.Bytes(), &line); err != nil {
		t.Fatalf("want exactly one JSON line, got %q: %v", out.String(), err)
	}
	// The CloudWatch alarm on internal errors matches this field and value.
	if line["level"] != "ERROR" || line["msg"] != "boom" || line["path"] != "decks" {
		t.Errorf("line = %v", line)
	}
}

func TestNew_ElsewhereWritesTextAtDebugLevel(t *testing.T) {
	var out bytes.Buffer
	New(&out, false).Debug("shown")

	if !strings.Contains(out.String(), "level=DEBUG msg=shown") {
		t.Errorf("log = %q, want a debug line as text", out.String())
	}
}
