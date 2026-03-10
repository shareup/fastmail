package jmap

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testSession(apiURL string) *Session {
	return &Session{
		Username: "test@fastmail.com",
		APIURL:   apiURL,
		PrimaryAccounts: map[string]string{
			MailCapability: "u123",
		},
	}
}

func TestNewClient(t *testing.T) {
	session := testSession("https://api.example.com/jmap/api/")
	client, err := NewClient("token", session)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if client.AccountID() != "u123" {
		t.Errorf("AccountID() = %q, want %q", client.AccountID(), "u123")
	}
}

func TestNewClient_NoMailAccount(t *testing.T) {
	session := &Session{
		APIURL:          "https://api.example.com/jmap/api/",
		PrimaryAccounts: map[string]string{},
	}
	_, err := NewClient("token", session)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestClient_Call(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("expected Bearer token, got: %s", r.Header.Get("Authorization"))
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("expected Content-Type application/json, got: %s", r.Header.Get("Content-Type"))
		}

		resp := Response{
			MethodResponses: []Invocation{
				{Name: "Mailbox/get", Args: map[string]interface{}{"list": []interface{}{}}, CallID: "c0"},
			},
			SessionState: "state1",
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	session := testSession(server.URL)
	client, err := NewClient("test-token", session)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	req := &Request{
		Using: []string{CoreCapability, MailCapability},
		MethodCalls: []Invocation{
			{Name: "Mailbox/get", Args: map[string]interface{}{"accountId": "u123"}, CallID: "c0"},
		},
	}

	resp, err := client.Call(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(resp.MethodResponses) != 1 {
		t.Fatalf("expected 1 response, got %d", len(resp.MethodResponses))
	}
	if resp.MethodResponses[0].Name != "Mailbox/get" {
		t.Errorf("response name = %q, want %q", resp.MethodResponses[0].Name, "Mailbox/get")
	}
}

func TestClient_Call_HTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("server error"))
	}))
	defer server.Close()

	session := testSession(server.URL)
	client, _ := NewClient("token", session)

	req := &Request{
		Using:       []string{CoreCapability},
		MethodCalls: []Invocation{{Name: "test", Args: map[string]interface{}{}, CallID: "c0"}},
	}

	_, err := client.Call(req)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "500") {
		t.Errorf("error should mention status code, got: %v", err)
	}
}

func TestCallMethods_UsesCorePlusMail(t *testing.T) {
	var receivedUsing []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req Request
		json.NewDecoder(r.Body).Decode(&req)
		receivedUsing = req.Using
		resp := Response{
			MethodResponses: []Invocation{
				{Name: "Mailbox/get", Args: map[string]interface{}{"list": []interface{}{}}, CallID: "c0"},
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client, _ := NewClient("token", testSession(server.URL))
	client.CallMethods([]Invocation{
		{Name: "Mailbox/get", Args: map[string]interface{}{}, CallID: "c0"},
	})

	if len(receivedUsing) != 2 {
		t.Fatalf("expected 2 capabilities, got %d: %v", len(receivedUsing), receivedUsing)
	}
	if receivedUsing[0] != CoreCapability || receivedUsing[1] != MailCapability {
		t.Errorf("expected [core, mail], got %v", receivedUsing)
	}
}

func TestCallMethodsWithSubmission_UsesAllThree(t *testing.T) {
	var receivedUsing []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req Request
		json.NewDecoder(r.Body).Decode(&req)
		receivedUsing = req.Using
		resp := Response{
			MethodResponses: []Invocation{
				{Name: "Email/set", Args: map[string]interface{}{"created": map[string]interface{}{}}, CallID: "c0"},
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client, _ := NewClient("token", testSession(server.URL))
	client.CallMethodsWithSubmission([]Invocation{
		{Name: "EmailSubmission/set", Args: map[string]interface{}{}, CallID: "c0"},
	})

	if len(receivedUsing) != 3 {
		t.Fatalf("expected 3 capabilities, got %d: %v", len(receivedUsing), receivedUsing)
	}
	if receivedUsing[2] != SubmissionCapability {
		t.Errorf("expected submission capability, got %v", receivedUsing)
	}
}

func TestGetResponseArgs_Success(t *testing.T) {
	resp := &Response{
		MethodResponses: []Invocation{
			{Name: "Mailbox/get", Args: map[string]interface{}{"list": []interface{}{}}, CallID: "c0"},
		},
	}

	args, err := GetResponseArgs(resp, "c0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := args["list"]; !ok {
		t.Error("expected 'list' in args")
	}
}

func TestGetResponseArgs_MethodError(t *testing.T) {
	resp := &Response{
		MethodResponses: []Invocation{
			{Name: "error", Args: map[string]interface{}{"type": "invalidArguments", "description": "bad"}, CallID: "c0"},
		},
	}

	_, err := GetResponseArgs(resp, "c0")
	if err == nil {
		t.Fatal("expected error")
	}
	me, ok := err.(*MethodError)
	if !ok {
		t.Fatalf("expected *MethodError, got %T", err)
	}
	if me.Type != "invalidArguments" {
		t.Errorf("Type = %q, want %q", me.Type, "invalidArguments")
	}
}

func TestGetResponseArgs_NotFound(t *testing.T) {
	resp := &Response{
		MethodResponses: []Invocation{
			{Name: "Mailbox/get", Args: map[string]interface{}{}, CallID: "c0"},
		},
	}

	_, err := GetResponseArgs(resp, "c99")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "c99") {
		t.Errorf("error should mention missing callID, got: %v", err)
	}
}
