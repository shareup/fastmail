package jmap

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestInvocation_MarshalJSON(t *testing.T) {
	inv := Invocation{
		Name:   "Mailbox/get",
		Args:   map[string]interface{}{"accountId": "abc123"},
		CallID: "c0",
	}

	data, err := json.Marshal(inv)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should be a JSON array: ["Mailbox/get", {"accountId": "abc123"}, "c0"]
	got := string(data)
	if !strings.HasPrefix(got, "[") || !strings.HasSuffix(got, "]") {
		t.Errorf("expected JSON array, got: %s", got)
	}
	if !strings.Contains(got, `"Mailbox/get"`) {
		t.Errorf("expected method name, got: %s", got)
	}
	if !strings.Contains(got, `"accountId"`) {
		t.Errorf("expected accountId arg, got: %s", got)
	}
	if !strings.Contains(got, `"c0"`) {
		t.Errorf("expected callId, got: %s", got)
	}
}

func TestInvocation_UnmarshalJSON(t *testing.T) {
	data := `["Email/query", {"accountId": "abc", "limit": 10}, "c1"]`

	var inv Invocation
	if err := json.Unmarshal([]byte(data), &inv); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if inv.Name != "Email/query" {
		t.Errorf("Name = %q, want %q", inv.Name, "Email/query")
	}
	if inv.CallID != "c1" {
		t.Errorf("CallID = %q, want %q", inv.CallID, "c1")
	}
	if inv.Args["accountId"] != "abc" {
		t.Errorf("Args[accountId] = %v, want %q", inv.Args["accountId"], "abc")
	}
	// JSON numbers unmarshal as float64
	if limit, ok := inv.Args["limit"].(float64); !ok || limit != 10 {
		t.Errorf("Args[limit] = %v, want 10", inv.Args["limit"])
	}
}

func TestInvocation_UnmarshalJSON_InvalidArray(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{"not array", `"hello"`},
		{"wrong length", `["Email/query", {}]`},
		{"name not string", `[123, {}, "c0"]`},
		{"args not object", `["Email/query", "bad", "c0"]`},
		{"callId not string", `["Email/query", {}, 123]`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var inv Invocation
			if err := json.Unmarshal([]byte(tt.data), &inv); err == nil {
				t.Error("expected error, got nil")
			}
		})
	}
}

func TestInvocation_RoundTrip(t *testing.T) {
	original := Invocation{
		Name: "Email/get",
		Args: map[string]interface{}{
			"accountId":  "u1234",
			"ids":        []interface{}{"e1", "e2"},
			"properties": []interface{}{"id", "subject"},
		},
		CallID: "call0",
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}

	var decoded Invocation
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}

	if decoded.Name != original.Name {
		t.Errorf("Name = %q, want %q", decoded.Name, original.Name)
	}
	if decoded.CallID != original.CallID {
		t.Errorf("CallID = %q, want %q", decoded.CallID, original.CallID)
	}
}

func TestRequest_MarshalJSON(t *testing.T) {
	req := Request{
		Using: []string{CoreCapability, MailCapability},
		MethodCalls: []Invocation{
			{Name: "Mailbox/get", Args: map[string]interface{}{"accountId": "u1"}, CallID: "c0"},
		},
	}

	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got := string(data)
	if !strings.Contains(got, `"using"`) {
		t.Errorf("expected using field, got: %s", got)
	}
	if !strings.Contains(got, `"methodCalls"`) {
		t.Errorf("expected methodCalls field, got: %s", got)
	}
	if !strings.Contains(got, `"Mailbox/get"`) {
		t.Errorf("expected method name in output, got: %s", got)
	}
}

func TestResponse_UnmarshalJSON(t *testing.T) {
	data := `{
		"methodResponses": [
			["Mailbox/get", {"accountId": "u1", "list": []}, "c0"]
		],
		"sessionState": "state123"
	}`

	var resp Response
	if err := json.Unmarshal([]byte(data), &resp); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.SessionState != "state123" {
		t.Errorf("SessionState = %q, want %q", resp.SessionState, "state123")
	}
	if len(resp.MethodResponses) != 1 {
		t.Fatalf("expected 1 method response, got %d", len(resp.MethodResponses))
	}
	if resp.MethodResponses[0].Name != "Mailbox/get" {
		t.Errorf("method name = %q, want %q", resp.MethodResponses[0].Name, "Mailbox/get")
	}
}

func TestMethodError(t *testing.T) {
	err := &MethodError{Type: "invalidArguments", Description: "unknown property"}
	got := err.Error()
	if !strings.Contains(got, "invalidArguments") {
		t.Errorf("expected type in error, got: %s", got)
	}
	if !strings.Contains(got, "unknown property") {
		t.Errorf("expected description in error, got: %s", got)
	}

	err2 := &MethodError{Type: "serverFail"}
	got2 := err2.Error()
	if !strings.Contains(got2, "serverFail") {
		t.Errorf("expected type in error, got: %s", got2)
	}
}

func TestResultReference(t *testing.T) {
	ref := Ref("c0", "Email/query", "/ids")
	if ref.ResultOf != "c0" {
		t.Errorf("ResultOf = %q, want %q", ref.ResultOf, "c0")
	}
	if ref.Name != "Email/query" {
		t.Errorf("Name = %q, want %q", ref.Name, "Email/query")
	}
	if ref.Path != "/ids" {
		t.Errorf("Path = %q, want %q", ref.Path, "/ids")
	}
}
