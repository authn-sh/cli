package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestJSONFormat(t *testing.T) {
	var buf bytes.Buffer
	w := NewWriter(&buf, "json")
	if err := w.Table([]string{"K"}, [][]string{{"v"}}, map[string]string{"k": "v"}); err != nil {
		t.Fatal(err)
	}
	var out map[string]string
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("not json: %v: %s", err, buf.String())
	}
	if out["k"] != "v" {
		t.Fatalf("got %v", out)
	}
}

func TestTableFormat(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	var buf bytes.Buffer
	w := NewWriter(&buf, "table")
	if err := w.Table([]string{"NAME", "ID"}, [][]string{{"alice", "u_1"}}, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "NAME") || !strings.Contains(buf.String(), "alice") {
		t.Fatalf("table missing content: %q", buf.String())
	}
}
