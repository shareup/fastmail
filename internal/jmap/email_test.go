package jmap

import (
	"encoding/json"
	"testing"
)

func TestEmailCreateAndSendArgs_TextBodyOnlyHasPartIDAndType(t *testing.T) {
	email := EmailForSend{
		MailboxIDs: map[string]bool{"mb1": true},
		From:       []EmailAddress{{Email: "sender@example.com"}},
		To:         []EmailAddress{{Email: "recipient@example.com"}},
		Subject:    "Test",
		TextBody:   []BodyPart{{PartID: "body", Type: "text/plain"}},
		BodyValues: map[string]BodyValue{"body": {Value: "Hello"}},
	}

	calls, err := EmailCreateAndSendArgs("u123", email, "id1", "mb-drafts", "mb-sent")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Extract the email create args
	createArgs := calls[0].Args["create"].(map[string]interface{})
	draft := createArgs["draft"].(map[string]interface{})
	textBody := draft["textBody"]

	// Marshal to JSON to verify only partId and type are present
	data, err := json.Marshal(textBody)
	if err != nil {
		t.Fatalf("failed to marshal textBody: %v", err)
	}

	// Parse back to check fields
	var parts []map[string]interface{}
	if err := json.Unmarshal(data, &parts); err != nil {
		t.Fatalf("failed to unmarshal textBody: %v", err)
	}

	if len(parts) != 1 {
		t.Fatalf("expected 1 part, got %d", len(parts))
	}

	part := parts[0]
	if part["partId"] != "body" {
		t.Errorf("partId = %v, want %q", part["partId"], "body")
	}
	if part["type"] != "text/plain" {
		t.Errorf("type = %v, want %q", part["type"], "text/plain")
	}

	// Ensure read-only fields are NOT present
	for _, field := range []string{"size", "blobId", "name", "charset"} {
		if _, ok := part[field]; ok {
			t.Errorf("unexpected read-only field %q in textBody", field)
		}
	}
}

func strPtrJmap(s string) *string { return &s }

func boolPtr(b bool) *bool { return &b }

func TestEmailQueryArgs_SingleKeyword(t *testing.T) {
	opts := EmailQueryOptions{AccountID: "u1", Unread: boolPtr(true)}
	args := EmailQueryArgs(opts)
	filter := args["filter"].(map[string]interface{})
	if filter["notKeyword"] != "$seen" {
		t.Errorf("expected notKeyword=$seen for unread=true, got filter: %v", filter)
	}
}

func TestEmailQueryArgs_UnreadFalseAndFlagged(t *testing.T) {
	// --unread=false --flagged should not collide
	unread := false
	flagged := true
	opts := EmailQueryOptions{AccountID: "u1", Unread: &unread, Flagged: &flagged}
	args := EmailQueryArgs(opts)
	filter := args["filter"].(map[string]interface{})

	// Both use hasKeyword but with different values — should use FilterOperator
	// Check if it's a flat filter with both, or a wrapped AND
	if op, ok := filter["operator"]; ok {
		if op != "AND" {
			t.Errorf("expected AND operator, got: %v", op)
		}
		conditions := filter["conditions"].([]map[string]interface{})
		foundSeen := false
		foundFlagged := false
		for _, c := range conditions {
			if c["hasKeyword"] == "$seen" {
				foundSeen = true
			}
			if c["hasKeyword"] == "$flagged" {
				foundFlagged = true
			}
		}
		if !foundSeen {
			t.Error("expected hasKeyword=$seen in conditions")
		}
		if !foundFlagged {
			t.Error("expected hasKeyword=$flagged in conditions")
		}
	} else {
		// If flat, both should be present (which means no collision)
		// This branch shouldn't happen for hasKeyword collision
		t.Error("expected FilterOperator for hasKeyword collision")
	}
}

func TestEmailQueryArgs_UnreadAndFlaggedFalse(t *testing.T) {
	// --unread --flagged=false — both use notKeyword
	unread := true
	flagged := false
	opts := EmailQueryOptions{AccountID: "u1", Unread: &unread, Flagged: &flagged}
	args := EmailQueryArgs(opts)
	filter := args["filter"].(map[string]interface{})

	if op, ok := filter["operator"]; ok {
		if op != "AND" {
			t.Errorf("expected AND operator, got: %v", op)
		}
		conditions := filter["conditions"].([]map[string]interface{})
		foundSeen := false
		foundFlagged := false
		for _, c := range conditions {
			if c["notKeyword"] == "$seen" {
				foundSeen = true
			}
			if c["notKeyword"] == "$flagged" {
				foundFlagged = true
			}
		}
		if !foundSeen {
			t.Error("expected notKeyword=$seen in conditions")
		}
		if !foundFlagged {
			t.Error("expected notKeyword=$flagged in conditions")
		}
	} else {
		t.Error("expected FilterOperator for notKeyword collision")
	}
}

func TestEmailQueryArgs_NoKeywordCollision(t *testing.T) {
	// --unread --flagged — uses notKeyword=$seen + hasKeyword=$flagged (no collision)
	unread := true
	flagged := true
	opts := EmailQueryOptions{AccountID: "u1", Unread: &unread, Flagged: &flagged}
	args := EmailQueryArgs(opts)
	filter := args["filter"].(map[string]interface{})

	// Should be flat (no collision)
	if _, ok := filter["operator"]; ok {
		t.Error("expected flat filter (no collision), got FilterOperator")
	}
	if filter["notKeyword"] != "$seen" {
		t.Errorf("expected notKeyword=$seen, got: %v", filter["notKeyword"])
	}
	if filter["hasKeyword"] != "$flagged" {
		t.Errorf("expected hasKeyword=$flagged, got: %v", filter["hasKeyword"])
	}
}

func TestEmailQueryArgs_CCBCCFilter(t *testing.T) {
	opts := EmailQueryOptions{AccountID: "u1", CC: "carol@example.com", BCC: "secret@example.com"}
	args := EmailQueryArgs(opts)
	filter := args["filter"].(map[string]interface{})
	if filter["cc"] != "carol@example.com" {
		t.Errorf("expected cc filter, got: %v", filter["cc"])
	}
	if filter["bcc"] != "secret@example.com" {
		t.Errorf("expected bcc filter, got: %v", filter["bcc"])
	}
}

func TestEmailQueryArgs_Offset(t *testing.T) {
	opts := EmailQueryOptions{AccountID: "u1", Offset: 10}
	args := EmailQueryArgs(opts)
	if args["position"] != 10 {
		t.Errorf("expected position=10, got: %v", args["position"])
	}
}

func TestEmailQueryArgs_NoOffset(t *testing.T) {
	opts := EmailQueryOptions{AccountID: "u1"}
	args := EmailQueryArgs(opts)
	if _, ok := args["position"]; ok {
		t.Error("expected no position when offset is 0")
	}
}

func TestEmailSetCreateDraftArgs(t *testing.T) {
	email := EmailForSend{
		From:    []EmailAddress{{Email: "sender@example.com"}},
		To:      []EmailAddress{{Email: "recipient@example.com"}},
		Subject: "Draft subject",
	}
	args := EmailSetCreateDraftArgs("u1", email)
	if args["accountId"] != "u1" {
		t.Errorf("expected accountId=u1, got: %v", args["accountId"])
	}
	create := args["create"].(map[string]interface{})
	draft := create["draft"].(map[string]interface{})
	if draft["subject"] != "Draft subject" {
		t.Errorf("expected subject, got: %v", draft["subject"])
	}
	kw := draft["keywords"].(map[string]bool)
	if !kw["$draft"] || !kw["$seen"] {
		t.Errorf("expected $draft and $seen keywords, got: %v", kw)
	}
}

func TestEmailImportArgs(t *testing.T) {
	mailboxIDs := map[string]bool{"mb1": true}
	keywords := map[string]bool{"$seen": true}
	args := EmailImportArgs("u1", "B123", mailboxIDs, keywords)
	if args["accountId"] != "u1" {
		t.Errorf("expected accountId=u1, got: %v", args["accountId"])
	}
	emails := args["emails"].(map[string]interface{})
	imp := emails["import1"].(map[string]interface{})
	if imp["blobId"] != "B123" {
		t.Errorf("expected blobId=B123, got: %v", imp["blobId"])
	}
}

func TestEmailCreateAndSendArgs_WithAttachments(t *testing.T) {
	email := EmailForSend{
		MailboxIDs: map[string]bool{"mb1": true},
		From:       []EmailAddress{{Email: "sender@example.com"}},
		To:         []EmailAddress{{Email: "recipient@example.com"}},
		Subject:    "With attachment",
		TextBody:   []BodyPart{{PartID: "body", Type: "text/plain"}},
		BodyValues: map[string]BodyValue{"body": {Value: "See attached"}},
		Attachments: []BodyPart{
			{BlobID: "B123", Type: "application/pdf", Size: 2048, Name: strPtrJmap("report.pdf")},
			{BlobID: "B456", Type: "image/png", Size: 4096, Name: strPtrJmap("chart.png")},
		},
	}

	calls, err := EmailCreateAndSendArgs("u123", email, "id1", "mb-drafts", "mb-sent")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	createArgs := calls[0].Args["create"].(map[string]interface{})
	draft := createArgs["draft"].(map[string]interface{})

	attsRaw, ok := draft["attachments"]
	if !ok {
		t.Fatal("expected attachments in draft")
	}

	atts := attsRaw.([]map[string]interface{})
	if len(atts) != 2 {
		t.Fatalf("expected 2 attachments, got %d", len(atts))
	}

	if atts[0]["blobId"] != "B123" {
		t.Errorf("attachment[0].blobId = %v, want %q", atts[0]["blobId"], "B123")
	}
	if atts[0]["type"] != "application/pdf" {
		t.Errorf("attachment[0].type = %v, want %q", atts[0]["type"], "application/pdf")
	}
	if atts[0]["name"] != "report.pdf" {
		t.Errorf("attachment[0].name = %v, want %q", atts[0]["name"], "report.pdf")
	}
	if atts[1]["blobId"] != "B456" {
		t.Errorf("attachment[1].blobId = %v, want %q", atts[1]["blobId"], "B456")
	}
}

func TestEmailCreateAndSendArgs_NoAttachments(t *testing.T) {
	email := EmailForSend{
		MailboxIDs: map[string]bool{"mb1": true},
		From:       []EmailAddress{{Email: "sender@example.com"}},
		To:         []EmailAddress{{Email: "recipient@example.com"}},
		Subject:    "No attachment",
	}

	calls, err := EmailCreateAndSendArgs("u123", email, "id1", "mb-drafts", "mb-sent")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	createArgs := calls[0].Args["create"].(map[string]interface{})
	draft := createArgs["draft"].(map[string]interface{})

	if _, ok := draft["attachments"]; ok {
		t.Error("expected no attachments key when none provided")
	}
}

func TestEmailCreateAndSendArgs_OmitsMailboxIDsWhenNil(t *testing.T) {
	email := EmailForSend{
		From:    []EmailAddress{{Email: "sender@example.com"}},
		To:      []EmailAddress{{Email: "recipient@example.com"}},
		Subject: "Test",
	}

	calls, err := EmailCreateAndSendArgs("u123", email, "id1", "mb-drafts", "mb-sent")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	createArgs := calls[0].Args["create"].(map[string]interface{})
	draft := createArgs["draft"].(map[string]interface{})

	if _, ok := draft["mailboxIds"]; ok {
		t.Error("expected mailboxIds to be omitted when nil")
	}
}

func TestEmailCreateAndSendArgs_OnSuccessUpdateEmail(t *testing.T) {
	email := EmailForSend{
		MailboxIDs: map[string]bool{"mb-drafts": true},
		From:       []EmailAddress{{Email: "sender@example.com"}},
		To:         []EmailAddress{{Email: "recipient@example.com"}},
		Subject:    "Test",
	}

	calls, err := EmailCreateAndSendArgs("u123", email, "id1", "mb-drafts", "mb-sent")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// The submission call (c1) should have onSuccessUpdateEmail
	submissionArgs := calls[1].Args
	onSuccess, ok := submissionArgs["onSuccessUpdateEmail"].(map[string]interface{})
	if !ok {
		t.Fatal("expected onSuccessUpdateEmail in submission args")
	}

	patch, ok := onSuccess["#send"].(map[string]interface{})
	if !ok {
		t.Fatal("expected #send key in onSuccessUpdateEmail")
	}

	// Should remove from drafts
	if patch["mailboxIds/mb-drafts"] != nil {
		t.Errorf("expected mailboxIds/mb-drafts = nil, got: %v", patch["mailboxIds/mb-drafts"])
	}
	// Should add to sent
	if patch["mailboxIds/mb-sent"] != true {
		t.Errorf("expected mailboxIds/mb-sent = true, got: %v", patch["mailboxIds/mb-sent"])
	}
	// Should remove $draft keyword
	if patch["keywords/$draft"] != nil {
		t.Errorf("expected keywords/$draft = nil, got: %v", patch["keywords/$draft"])
	}
}

func TestEmailCreateAndSendArgs_NoOnSuccessWhenMailboxIDsMissing(t *testing.T) {
	email := EmailForSend{
		From:    []EmailAddress{{Email: "sender@example.com"}},
		To:      []EmailAddress{{Email: "recipient@example.com"}},
		Subject: "Test",
	}

	calls, err := EmailCreateAndSendArgs("u123", email, "id1", "", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	submissionArgs := calls[1].Args
	if _, ok := submissionArgs["onSuccessUpdateEmail"]; ok {
		t.Error("expected no onSuccessUpdateEmail when mailbox IDs are empty")
	}
}

func TestEmailCreateAndSendArgs_IncludesMailboxIDsWhenSet(t *testing.T) {
	email := EmailForSend{
		MailboxIDs: map[string]bool{"mb-drafts": true},
		From:       []EmailAddress{{Email: "sender@example.com"}},
		To:         []EmailAddress{{Email: "recipient@example.com"}},
		Subject:    "Test",
	}

	calls, err := EmailCreateAndSendArgs("u123", email, "id1", "mb-drafts", "mb-sent")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	createArgs := calls[0].Args["create"].(map[string]interface{})
	draft := createArgs["draft"].(map[string]interface{})

	mailboxIDs, ok := draft["mailboxIds"].(map[string]bool)
	if !ok {
		t.Fatal("expected mailboxIds to be present")
	}
	if !mailboxIDs["mb-drafts"] {
		t.Errorf("expected mb-drafts in mailboxIds, got: %v", mailboxIDs)
	}
}
