package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestResolveFormat(t *testing.T) {
	tests := []struct {
		name   string
		format string
		isTTY  bool
		want   OutputFormat
	}{
		{"auto with TTY defaults to table", "auto", true, FormatTable},
		{"auto without TTY defaults to plain", "auto", false, FormatPlain},
		{"empty with TTY defaults to table", "", true, FormatTable},
		{"empty without TTY defaults to plain", "", false, FormatPlain},
		{"explicit plain", "plain", true, FormatPlain},
		{"explicit table", "table", false, FormatTable},
		{"explicit json", "json", true, FormatJSON},
		{"explicit jsonl", "jsonl", true, FormatJSONL},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := resolveFormat(tt.format, func() bool { return tt.isTTY })
			if got != tt.want {
				t.Errorf("resolveFormat(%q, %v) = %q, want %q", tt.format, tt.isTTY, got, tt.want)
			}
		})
	}
}

func TestParseFields(t *testing.T) {
	available := []string{"id", "name", "email"}

	tests := []struct {
		name      string
		input     string
		want      []string
		wantErr   bool
		errSubstr string
	}{
		{"empty returns nil", "", nil, false, ""},
		{"single valid field", "id", []string{"id"}, false, ""},
		{"multiple valid fields", "id,name,email", []string{"id", "name", "email"}, false, ""},
		{"trimmed valid fields", "id, name", []string{"id", "name"}, false, ""},
		{"trimmed valid fields with outer whitespace", " id , email ", []string{"id", "email"}, false, ""},
		{"unknown field", "id,bogus", nil, true, "unknown field"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseFields(tt.input, available)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if tt.errSubstr != "" && !strings.Contains(err.Error(), tt.errSubstr) {
					t.Errorf("error %q should contain %q", err.Error(), tt.errSubstr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.want == nil && got != nil {
				t.Errorf("expected nil, got %v", got)
			}
			if tt.want != nil {
				if len(got) != len(tt.want) {
					t.Fatalf("got %d fields, want %d", len(got), len(tt.want))
				}
				for i := range tt.want {
					if got[i] != tt.want[i] {
						t.Errorf("field[%d] = %q, want %q", i, got[i], tt.want[i])
					}
				}
			}
		})
	}
}

func TestWriteTable(t *testing.T) {
	var buf bytes.Buffer
	headers := []string{"name", "count"}
	rows := [][]string{
		{"Alice", "5"},
		{"Bob", "12"},
	}

	err := writeTable(&buf, headers, rows)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "NAME") {
		t.Errorf("expected uppercase header NAME, got: %q", output)
	}
	if !strings.Contains(output, "Alice") {
		t.Errorf("expected Alice in output, got: %q", output)
	}
}

func TestWriteTable_NoHeader(t *testing.T) {
	oldNoHeader := noHeader
	noHeader = true
	defer func() { noHeader = oldNoHeader }()

	var buf bytes.Buffer
	headers := []string{"name", "count"}
	rows := [][]string{
		{"Alice", "5"},
		{"Bob", "12"},
	}

	err := writeTable(&buf, headers, rows)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if strings.Contains(output, "NAME") {
		t.Errorf("expected no header row, got: %q", output)
	}
	if !strings.Contains(output, "Alice") {
		t.Errorf("expected Alice in output, got: %q", output)
	}
	if !strings.Contains(output, "Bob") {
		t.Errorf("expected Bob in output, got: %q", output)
	}

	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) != 2 {
		t.Errorf("expected 2 lines (no header), got %d: %q", len(lines), output)
	}
}

func TestWriteTable_Empty(t *testing.T) {
	var buf bytes.Buffer
	err := writeTable(&buf, []string{"name"}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if buf.String() != "" {
		t.Errorf("expected empty output, got: %q", buf.String())
	}
}

func TestWritePlain(t *testing.T) {
	var buf bytes.Buffer
	rows := [][]string{
		{"Alice", "5"},
		{"Bob", "12"},
	}

	err := writePlain(&buf, rows)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}
	if lines[0] != "Alice\t5" {
		t.Errorf("line 0 = %q, want %q", lines[0], "Alice\t5")
	}
}

func TestWriteJSON(t *testing.T) {
	var buf bytes.Buffer
	data := []map[string]interface{}{
		{"name": "Alice", "count": 5},
	}

	err := writeJSON(&buf, data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(buf.String(), `"name": "Alice"`) {
		t.Errorf("expected JSON with name Alice, got: %q", buf.String())
	}
}

func TestWriteJSON_DoesNotEscapeHTMLCharacters(t *testing.T) {
	var buf bytes.Buffer
	data := map[string]interface{}{
		"from":    "Alice <alice@example.com>",
		"subject": "A & B",
		"html":    "<p>Hello & welcome</p>",
	}

	err := writeJSON(&buf, data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "Alice <alice@example.com>") {
		t.Fatalf("expected literal angle brackets, got: %q", output)
	}
	if !strings.Contains(output, "A & B") {
		t.Fatalf("expected literal ampersand, got: %q", output)
	}
	if !strings.Contains(output, "<p>Hello & welcome</p>") {
		t.Fatalf("expected literal HTML fragment, got: %q", output)
	}
	if strings.Contains(output, `\u003c`) || strings.Contains(output, `\u003e`) || strings.Contains(output, `\u0026`) {
		t.Fatalf("expected JSON output without HTML-style escapes, got: %q", output)
	}
}

func TestWriteJSONLine_DoesNotEscapeHTMLCharacters(t *testing.T) {
	var buf bytes.Buffer
	data := map[string]interface{}{
		"from": "Alice <alice@example.com>",
		"text": "A & B",
	}

	err := writeJSONLine(&buf, data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "Alice <alice@example.com>") {
		t.Fatalf("expected literal angle brackets, got: %q", output)
	}
	if !strings.Contains(output, "A & B") {
		t.Fatalf("expected literal ampersand, got: %q", output)
	}
	if strings.Contains(output, `\u003c`) || strings.Contains(output, `\u003e`) || strings.Contains(output, `\u0026`) {
		t.Fatalf("expected JSON line without HTML-style escapes, got: %q", output)
	}
}

func TestWriteJSONL(t *testing.T) {
	var buf bytes.Buffer
	items := []map[string]interface{}{
		{"name": "Alice"},
		{"name": "Bob"},
	}

	err := writeJSONL(&buf, items)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}
}

func TestWriteJSONL_DoesNotEscapeHTMLCharacters(t *testing.T) {
	var buf bytes.Buffer
	items := []map[string]interface{}{
		{"from": "Alice <alice@example.com>", "subject": "A & B"},
		{"html": "<p>Hello & welcome</p>"},
	}

	err := writeJSONL(&buf, items)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "Alice <alice@example.com>") {
		t.Fatalf("expected literal angle brackets, got: %q", output)
	}
	if !strings.Contains(output, "A & B") {
		t.Fatalf("expected literal ampersand, got: %q", output)
	}
	if !strings.Contains(output, "<p>Hello & welcome</p>") {
		t.Fatalf("expected literal HTML fragment, got: %q", output)
	}
	if strings.Contains(output, `\u003c`) || strings.Contains(output, `\u003e`) || strings.Contains(output, `\u0026`) {
		t.Fatalf("expected JSONL output without HTML-style escapes, got: %q", output)
	}
}
