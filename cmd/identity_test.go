package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/shareup/fastmail/internal/jmap"
)

func TestRunIdentityList_Success(t *testing.T) {
	mock := &mockClient{
		identities: []jmap.Identity{
			{ID: "id1", Name: "Alice Smith", Email: "alice@example.com"},
			{ID: "id2", Name: "Alice (Work)", Email: "alice@company.com"},
		},
	}

	var out, stderr bytes.Buffer
	opts := identityListOptions{format: FormatPlain}
	err := runIdentityList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "Alice Smith") {
		t.Errorf("expected Alice Smith, got: %q", output)
	}
	if !strings.Contains(output, "alice@company.com") {
		t.Errorf("expected work email, got: %q", output)
	}
}

func TestRunIdentityList_Empty(t *testing.T) {
	mock := &mockClient{identities: []jmap.Identity{}}

	var out, stderr bytes.Buffer
	opts := identityListOptions{format: FormatPlain}
	err := runIdentityList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(stderr.String(), "No identities found") {
		t.Errorf("expected empty message, got: %q", stderr.String())
	}
}

func TestRunIdentityList_Error(t *testing.T) {
	mock := &mockClient{identitiesErr: errors.New("api error")}

	var out, stderr bytes.Buffer
	opts := identityListOptions{format: FormatPlain}
	err := runIdentityList(mock, &out, &stderr, opts)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRunIdentityList_Quiet(t *testing.T) {
	mock := &mockClient{
		identities: []jmap.Identity{
			{ID: "id1", Name: "Alice", Email: "alice@example.com"},
		},
	}

	var out, stderr bytes.Buffer
	opts := identityListOptions{quiet: true}
	err := runIdentityList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if strings.TrimSpace(out.String()) != "id1" {
		t.Errorf("expected just ID, got: %q", out.String())
	}
}

func TestRunIdentityList_JSON(t *testing.T) {
	mock := &mockClient{
		identities: []jmap.Identity{
			{ID: "id1", Name: "Alice", Email: "alice@example.com"},
		},
	}

	var out, stderr bytes.Buffer
	opts := identityListOptions{format: FormatJSON, fields: []string{"id", "name", "email"}}
	err := runIdentityList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(out.String(), `"email": "alice@example.com"`) {
		t.Errorf("expected JSON with email, got: %q", out.String())
	}
}

func TestRunIdentityList_Table(t *testing.T) {
	mock := &mockClient{
		identities: []jmap.Identity{
			{ID: "id1", Name: "Alice", Email: "alice@example.com"},
		},
	}

	var out, stderr bytes.Buffer
	opts := identityListOptions{format: FormatTable}
	err := runIdentityList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(out.String(), "NAME") {
		t.Errorf("expected table header, got: %q", out.String())
	}
}

func TestRunIdentityList_JSONL_IsOneObjectPerLine(t *testing.T) {
	mock := &mockClient{
		identities: []jmap.Identity{
			{ID: "id1", Name: "Alice", Email: "alice@example.com"},
			{ID: "id2", Name: "Bob", Email: "bob@example.com"},
		},
	}

	var out, stderr bytes.Buffer
	opts := identityListOptions{format: FormatJSONL, fields: []string{"id", "email"}}
	err := runIdentityList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d: %q", len(lines), out.String())
	}
	for _, line := range lines {
		var got map[string]interface{}
		if err := json.Unmarshal([]byte(line), &got); err != nil {
			t.Fatalf("line is not valid JSON: %v\nline: %q", err, line)
		}
	}
}
