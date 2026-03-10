package cmd

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shareup/fastmail/internal/jmap"
)

func TestRunEmailImport_Success(t *testing.T) {
	tmpDir := t.TempDir()
	emlPath := filepath.Join(tmpDir, "msg.eml")
	os.WriteFile(emlPath, []byte("From: a@b.com\nSubject: Test\n\nBody"), 0644)

	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb-inbox", Name: "Inbox", Role: strPtr("inbox")},
		},
		uploadResponse: &jmap.BlobUploadResponse{
			BlobID: "B-import-1",
			Type:   "message/rfc822",
			Size:   35,
		},
		importedEmailID: "e-imported-1",
	}

	var out, stderr bytes.Buffer
	opts := emailImportOptions{}
	err := runEmailImport(mock, &out, &stderr, []string{emlPath}, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if strings.TrimSpace(out.String()) != "e-imported-1" {
		t.Errorf("expected imported ID, got: %q", out.String())
	}
	if mock.importedBlobID != "B-import-1" {
		t.Errorf("blobID = %q, want %q", mock.importedBlobID, "B-import-1")
	}
	if !mock.importedMailboxIDs["mb-inbox"] {
		t.Errorf("expected inbox in mailbox IDs, got: %v", mock.importedMailboxIDs)
	}
	if !mock.importedKeywords["$seen"] {
		t.Errorf("expected $seen keyword, got: %v", mock.importedKeywords)
	}
	if !strings.Contains(stderr.String(), "Imported") {
		t.Errorf("expected import message, got: %q", stderr.String())
	}
}

func TestRunEmailImport_CustomMailbox(t *testing.T) {
	tmpDir := t.TempDir()
	emlPath := filepath.Join(tmpDir, "msg.eml")
	os.WriteFile(emlPath, []byte("From: a@b.com\nSubject: Test\n\nBody"), 0644)

	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb-archive", Name: "Archive", Role: strPtr("archive")},
		},
		uploadResponse: &jmap.BlobUploadResponse{
			BlobID: "B-import-2",
			Type:   "message/rfc822",
			Size:   35,
		},
		importedEmailID: "e-imported-2",
	}

	var out, stderr bytes.Buffer
	opts := emailImportOptions{mailbox: "Archive"}
	err := runEmailImport(mock, &out, &stderr, []string{emlPath}, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !mock.importedMailboxIDs["mb-archive"] {
		t.Errorf("expected archive in mailbox IDs, got: %v", mock.importedMailboxIDs)
	}
}

func TestRunEmailImport_DryRun(t *testing.T) {
	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb-inbox", Name: "Inbox", Role: strPtr("inbox")},
		},
	}

	var out, stderr bytes.Buffer
	opts := emailImportOptions{dryRun: true}
	err := runEmailImport(mock, &out, &stderr, []string{"msg.eml"}, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.importedBlobID != "" {
		t.Error("should not import in dry-run")
	}
	if !strings.Contains(stderr.String(), "Would import") {
		t.Errorf("expected dry-run message, got: %q", stderr.String())
	}
}

func TestRunEmailImport_PathTraversal(t *testing.T) {
	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb-inbox", Name: "Inbox", Role: strPtr("inbox")},
		},
	}

	var out, stderr bytes.Buffer
	opts := emailImportOptions{}
	err := runEmailImport(mock, &out, &stderr, []string{"../evil.eml"}, opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "invalid file path") {
		t.Errorf("expected path error, got: %v", err)
	}
}

func TestRunEmailImport_MultipleFiles(t *testing.T) {
	tmpDir := t.TempDir()
	eml1 := filepath.Join(tmpDir, "msg1.eml")
	eml2 := filepath.Join(tmpDir, "msg2.eml")
	os.WriteFile(eml1, []byte("msg1"), 0644)
	os.WriteFile(eml2, []byte("msg2"), 0644)

	callCount := 0
	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb-inbox", Name: "Inbox", Role: strPtr("inbox")},
		},
		uploadResponse: &jmap.BlobUploadResponse{
			BlobID: "B-multi",
			Type:   "message/rfc822",
			Size:   4,
		},
		importedEmailID: "e-multi",
	}
	_ = callCount

	var out, stderr bytes.Buffer
	opts := emailImportOptions{}
	err := runEmailImport(mock, &out, &stderr, []string{eml1, eml2}, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Errorf("expected 2 imported IDs, got %d: %v", len(lines), lines)
	}
}

func TestRunEmailImport_UploadError(t *testing.T) {
	tmpDir := t.TempDir()
	emlPath := filepath.Join(tmpDir, "msg.eml")
	os.WriteFile(emlPath, []byte("msg"), 0644)

	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb-inbox", Name: "Inbox", Role: strPtr("inbox")},
		},
		uploadErr: errors.New("upload failed"),
	}

	var out, stderr bytes.Buffer
	opts := emailImportOptions{}
	err := runEmailImport(mock, &out, &stderr, []string{emlPath}, opts)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRunEmailImport_ImportError(t *testing.T) {
	tmpDir := t.TempDir()
	emlPath := filepath.Join(tmpDir, "msg.eml")
	os.WriteFile(emlPath, []byte("msg"), 0644)

	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb-inbox", Name: "Inbox", Role: strPtr("inbox")},
		},
		uploadResponse: &jmap.BlobUploadResponse{
			BlobID: "B-err",
			Type:   "message/rfc822",
			Size:   3,
		},
		importEmailErr: errors.New("import failed"),
	}

	var out, stderr bytes.Buffer
	opts := emailImportOptions{}
	err := runEmailImport(mock, &out, &stderr, []string{emlPath}, opts)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRunEmailImport_Quiet(t *testing.T) {
	tmpDir := t.TempDir()
	emlPath := filepath.Join(tmpDir, "msg.eml")
	os.WriteFile(emlPath, []byte("msg"), 0644)

	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb-inbox", Name: "Inbox", Role: strPtr("inbox")},
		},
		uploadResponse: &jmap.BlobUploadResponse{
			BlobID: "B-q",
			Type:   "message/rfc822",
			Size:   3,
		},
		importedEmailID: "e-q",
	}

	var out, stderr bytes.Buffer
	opts := emailImportOptions{quiet: true}
	err := runEmailImport(mock, &out, &stderr, []string{emlPath}, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if strings.Contains(stderr.String(), "Imported") {
		t.Errorf("quiet mode should suppress import message, got: %q", stderr.String())
	}
	if strings.TrimSpace(out.String()) != "e-q" {
		t.Errorf("expected ID on stdout, got: %q", out.String())
	}
}
