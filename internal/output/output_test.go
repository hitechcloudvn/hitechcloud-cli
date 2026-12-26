package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

var sample = map[string]any{"services": []any{
	map[string]any{"id": float64(1), "domain": "a.example", "status": "Active", "total": "10.00"},
	map[string]any{"id": float64(2), "domain": "b.example", "status": "Suspended", "total": "20.00"},
}}

func TestListJSONOutputsRawResponse(t *testing.T) {
	var buf bytes.Buffer
	p := &Printer{Out: &buf, Format: JSON}
	if err := p.List(ExtractList(sample, "services"), nil, sample); err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, buf.String())
	}
	if len(got["services"].([]any)) != 2 {
		t.Fatalf("got %v", got)
	}
}

func TestListTable(t *testing.T) {
	var buf bytes.Buffer
	p := &Printer{Out: &buf, Format: Table}
	cols := []Column{Col("id", "id"), Col("domain", "domain"), Col("status", "status")}
	if err := p.List(ExtractList(sample, "services"), cols, sample); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 3 || !strings.HasPrefix(lines[0], "ID") || !strings.Contains(lines[2], "Suspended") {
		t.Fatalf("table:\n%s", buf.String())
	}
}

func TestListQuietPrintsIDs(t *testing.T) {
	var buf bytes.Buffer
	p := &Printer{Out: &buf, Format: Table, Quiet: true}
	if err := p.List(ExtractList(sample, "services"), []Column{Col("id", "id")}, sample); err != nil {
		t.Fatal(err)
	}
	if buf.String() != "1\n2\n" {
		t.Fatalf("quiet = %q", buf.String())
	}
}

func TestYAML(t *testing.T) {
	var buf bytes.Buffer
	p := &Printer{Out: &buf, Format: YAML}
	if err := p.Auto(map[string]any{"a": "b"}); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(buf.String()) != "a: b" {
		t.Fatalf("yaml = %q", buf.String())
	}
}

func TestAutoColumnsAndCell(t *testing.T) {
	cols := AutoColumns([]map[string]any{{"zeta": 1.0, "id": 2.0, "nested": map[string]any{}}}, 5)
	if len(cols) != 2 || cols[0].Header != "id" {
		t.Fatalf("cols = %+v", cols)
	}
	if Cell(3.0) != "3" || Cell(2.5) != "2.5" || Cell(nil) != "" || Cell(true) != "true" {
		t.Fatal("cell formatting")
	}
	if ValidateFormat("xml") == nil {
		t.Fatal("xml accepted")
	}
}
