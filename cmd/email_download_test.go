package cmd

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/shareup/fastmail/internal/jmap"
)

func makeDownloadTestEmail() *jmap.Email {
	return &jmap.Email{
		ID:         "e1",
		Subject:    "With Attachments",
		From:       []jmap.EmailAddress{{Email: "a@b.com"}},
		To:         []jmap.EmailAddress{{Email: "c@d.com"}},
		ReceivedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		Keywords:   map[string]bool{"$seen": true},
		Preview:    "content",
		Attachments: []jmap.BodyPart{
			{PartID: "2", BlobID: "blob-pdf", Type: "application/pdf", Size: 1024, Name: strPtr("report.pdf")},
			{PartID: "3", BlobID: "blob-txt", Type: "text/plain", Size: 42, Name: strPtr("notes.txt")},
		},
	}
}

func TestRunEmailDownload_SingleAttachmentStdout(t *testing.T) {
	email := &jmap.Email{
		ID:         "e1",
		Subject:    "One Attachment",
		From:       []jmap.EmailAddress{{Email: "a@b.com"}},
		To:         []jmap.EmailAddress{{Email: "c@d.com"}},
		ReceivedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		Keywords:   map[string]bool{"$seen": true},
		Attachments: []jmap.BodyPart{
			{PartID: "2", BlobID: "blob-txt", Type: "text/plain", Size: 13, Name: strPtr("hello.txt")},
		},
	}
	mock := &mockClient{
		email:        email,
		downloadData: io.NopCloser(strings.NewReader("Hello, world!")),
	}

	var out, stderr bytes.Buffer
	opts := emailDownloadOptions{isTTY: neverInteractive}
	err := runEmailDownload(mock, &out, &stderr, "e1", "", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if out.String() != "Hello, world!" {
		t.Errorf("expected file content, got: %q", out.String())
	}
	if mock.downloadedBlobID != "blob-txt" {
		t.Errorf("downloaded blobID = %q, want %q", mock.downloadedBlobID, "blob-txt")
	}
}

func TestRunEmailDownload_SaveToFile(t *testing.T) {
	email := makeDownloadTestEmail()
	mock := &mockClient{
		email:        email,
		downloadData: io.NopCloser(strings.NewReader("PDF content")),
	}

	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "out.pdf")

	var out, stderr bytes.Buffer
	opts := emailDownloadOptions{file: path, isTTY: neverInteractive}
	err := runEmailDownload(mock, &out, &stderr, "e1", "report.pdf", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}
	if string(data) != "PDF content" {
		t.Errorf("file content = %q, want %q", string(data), "PDF content")
	}
}

func TestRunEmailDownload_SelectByName(t *testing.T) {
	email := makeDownloadTestEmail()
	mock := &mockClient{
		email:        email,
		downloadData: io.NopCloser(strings.NewReader("notes content")),
	}

	var out, stderr bytes.Buffer
	opts := emailDownloadOptions{isTTY: neverInteractive}
	err := runEmailDownload(mock, &out, &stderr, "e1", "notes.txt", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.downloadedBlobID != "blob-txt" {
		t.Errorf("downloaded blobID = %q, want %q", mock.downloadedBlobID, "blob-txt")
	}
}

func TestRunEmailDownload_SelectByIndex(t *testing.T) {
	email := makeDownloadTestEmail()
	mock := &mockClient{
		email:        email,
		downloadData: io.NopCloser(strings.NewReader("notes content")),
	}

	var out, stderr bytes.Buffer
	opts := emailDownloadOptions{index: 1, indexSet: true, isTTY: neverInteractive}
	err := runEmailDownload(mock, &out, &stderr, "e1", "", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.downloadedBlobID != "blob-txt" {
		t.Errorf("downloaded blobID = %q, want %q", mock.downloadedBlobID, "blob-txt")
	}
}

func TestRunEmailDownload_AllWithDir(t *testing.T) {
	email := makeDownloadTestEmail()
	callCount := 0
	mock := &mockClient{email: email}

	// We need a custom approach since the mock only returns one downloadData.
	// For this test, we just verify the mock doesn't error and files are created.
	// Override with a fresh reader each call by using a wrapper.
	origDownload := mock.downloadData
	_ = origDownload
	mock.downloadData = nil

	tmpDir := t.TempDir()

	// Set up a mock that returns fresh data each time
	mockWithMultiDownload := &multiDownloadMock{
		mockClient: mockClient{email: email},
		downloads: map[string]string{
			"blob-pdf": "PDF data",
			"blob-txt": "Text data",
		},
		callCount: &callCount,
	}

	var out, stderr bytes.Buffer
	opts := emailDownloadOptions{all: true, dir: tmpDir, isTTY: neverInteractive}
	err := runEmailDownload(mockWithMultiDownload, &out, &stderr, "e1", "", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify files created
	data1, err := os.ReadFile(filepath.Join(tmpDir, "report.pdf"))
	if err != nil {
		t.Fatalf("report.pdf not created: %v", err)
	}
	if string(data1) != "PDF data" {
		t.Errorf("report.pdf = %q, want %q", string(data1), "PDF data")
	}

	data2, err := os.ReadFile(filepath.Join(tmpDir, "notes.txt"))
	if err != nil {
		t.Fatalf("notes.txt not created: %v", err)
	}
	if string(data2) != "Text data" {
		t.Errorf("notes.txt = %q, want %q", string(data2), "Text data")
	}

	if !strings.Contains(stderr.String(), "Saved") {
		t.Errorf("expected progress messages, got stderr: %q", stderr.String())
	}
}

// multiDownloadMock extends mockClient to return different data per blobID.
type multiDownloadMock struct {
	mockClient
	downloads map[string]string
	callCount *int
}

func (m *multiDownloadMock) DownloadBlob(blobID, name, contentType string) (io.ReadCloser, error) {
	*m.callCount++
	data, ok := m.downloads[blobID]
	if !ok {
		return nil, errors.New("blob not found")
	}
	return io.NopCloser(strings.NewReader(data)), nil
}

func TestRunEmailDownload_NoAttachments(t *testing.T) {
	email := &jmap.Email{
		ID:         "e1",
		Subject:    "No Attachments",
		From:       []jmap.EmailAddress{{Email: "a@b.com"}},
		To:         []jmap.EmailAddress{{Email: "c@d.com"}},
		ReceivedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		Keywords:   map[string]bool{"$seen": true},
	}
	mock := &mockClient{email: email}

	var out, stderr bytes.Buffer
	opts := emailDownloadOptions{isTTY: neverInteractive}
	err := runEmailDownload(mock, &out, &stderr, "e1", "", opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "no attachments") {
		t.Errorf("expected no attachments error, got: %v", err)
	}
}

func TestRunEmailDownload_NameNotFound(t *testing.T) {
	email := makeDownloadTestEmail()
	mock := &mockClient{email: email}

	var out, stderr bytes.Buffer
	opts := emailDownloadOptions{isTTY: neverInteractive}
	err := runEmailDownload(mock, &out, &stderr, "e1", "missing.doc", opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("expected not found error, got: %v", err)
	}
}

func TestRunEmailDownload_IndexOutOfBounds(t *testing.T) {
	email := makeDownloadTestEmail()
	mock := &mockClient{email: email}

	var out, stderr bytes.Buffer
	opts := emailDownloadOptions{index: 5, indexSet: true, isTTY: neverInteractive}
	err := runEmailDownload(mock, &out, &stderr, "e1", "", opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "out of range") {
		t.Errorf("expected out of range error, got: %v", err)
	}
}

func TestRunEmailDownload_AllWithoutDir(t *testing.T) {
	email := makeDownloadTestEmail()
	mock := &mockClient{email: email}

	var out, stderr bytes.Buffer
	opts := emailDownloadOptions{all: true, isTTY: neverInteractive}
	err := runEmailDownload(mock, &out, &stderr, "e1", "", opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "--dir") {
		t.Errorf("expected --dir error, got: %v", err)
	}
}

func TestRunEmailDownload_BinaryToTTY(t *testing.T) {
	email := &jmap.Email{
		ID:         "e1",
		Subject:    "Binary",
		From:       []jmap.EmailAddress{{Email: "a@b.com"}},
		To:         []jmap.EmailAddress{{Email: "c@d.com"}},
		ReceivedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		Keywords:   map[string]bool{"$seen": true},
		Attachments: []jmap.BodyPart{
			{PartID: "2", BlobID: "blob-img", Type: "image/png", Size: 1024, Name: strPtr("photo.png")},
		},
	}
	mock := &mockClient{email: email}

	var out, stderr bytes.Buffer
	opts := emailDownloadOptions{isTTY: alwaysInteractive}
	err := runEmailDownload(mock, &out, &stderr, "e1", "", opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "binary content") {
		t.Errorf("expected binary content error, got: %v", err)
	}
}

func TestRunEmailDownload_MultipleWithoutSelector(t *testing.T) {
	email := makeDownloadTestEmail()
	mock := &mockClient{email: email}

	var out, stderr bytes.Buffer
	opts := emailDownloadOptions{isTTY: neverInteractive}
	err := runEmailDownload(mock, &out, &stderr, "e1", "", opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "2 attachments") {
		t.Errorf("expected multiple attachments message, got: %v", err)
	}
}

func TestRunEmailDownload_DownloadError(t *testing.T) {
	email := &jmap.Email{
		ID:         "e1",
		Subject:    "Error",
		From:       []jmap.EmailAddress{{Email: "a@b.com"}},
		To:         []jmap.EmailAddress{{Email: "c@d.com"}},
		ReceivedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		Keywords:   map[string]bool{"$seen": true},
		Attachments: []jmap.BodyPart{
			{PartID: "2", BlobID: "blob-1", Type: "text/plain", Size: 10, Name: strPtr("file.txt")},
		},
	}
	mock := &mockClient{
		email:       email,
		downloadErr: errors.New("network error"),
	}

	var out, stderr bytes.Buffer
	opts := emailDownloadOptions{isTTY: neverInteractive}
	err := runEmailDownload(mock, &out, &stderr, "e1", "", opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "download") {
		t.Errorf("expected download error, got: %v", err)
	}
}

func TestRunEmailDownload_EmailNotFound(t *testing.T) {
	mock := &mockClient{email: nil}

	var out, stderr bytes.Buffer
	opts := emailDownloadOptions{isTTY: neverInteractive}
	err := runEmailDownload(mock, &out, &stderr, "nonexistent", "", opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("expected not found error, got: %v", err)
	}
}

func TestRunEmailDownload_InlineImageOnly(t *testing.T) {
	email := &jmap.Email{
		ID:         "e1",
		Subject:    "Inline Image",
		From:       []jmap.EmailAddress{{Email: "a@b.com"}},
		To:         []jmap.EmailAddress{{Email: "c@d.com"}},
		ReceivedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		Keywords:   map[string]bool{"$seen": true},
		TextBody: []jmap.BodyPart{
			{PartID: "1", BlobID: "blob-text", Type: "text/plain", Size: 5},
			{PartID: "2", BlobID: "blob-img", Type: "image/png", Size: 2048, Name: strPtr("photo.png")},
		},
		BodyValues: map[string]jmap.BodyValue{
			"1": {Value: "See attached image"},
		},
		HasAttachment: true,
		// Attachments is empty — the image is inline
	}
	mock := &mockClient{
		email:        email,
		downloadData: io.NopCloser(strings.NewReader("PNG data")),
	}

	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "photo.png")

	var out, stderr bytes.Buffer
	opts := emailDownloadOptions{file: path, isTTY: neverInteractive}
	err := runEmailDownload(mock, &out, &stderr, "e1", "", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}
	if string(data) != "PNG data" {
		t.Errorf("file content = %q, want %q", string(data), "PNG data")
	}
	if mock.downloadedBlobID != "blob-img" {
		t.Errorf("downloaded blobID = %q, want %q", mock.downloadedBlobID, "blob-img")
	}
}

func TestRunEmailDownload_MixedAttachmentsAndInline(t *testing.T) {
	email := &jmap.Email{
		ID:         "e1",
		Subject:    "Mixed",
		From:       []jmap.EmailAddress{{Email: "a@b.com"}},
		To:         []jmap.EmailAddress{{Email: "c@d.com"}},
		ReceivedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		Keywords:   map[string]bool{"$seen": true},
		TextBody: []jmap.BodyPart{
			{PartID: "1", BlobID: "blob-text", Type: "text/plain", Size: 5},
			{PartID: "3", BlobID: "blob-inline", Type: "image/jpeg", Size: 3000, Name: strPtr("inline.jpg")},
		},
		HTMLBody: []jmap.BodyPart{
			{PartID: "4", BlobID: "blob-html", Type: "text/html", Size: 50},
			{PartID: "3", BlobID: "blob-inline", Type: "image/jpeg", Size: 3000, Name: strPtr("inline.jpg")},
		},
		Attachments: []jmap.BodyPart{
			{PartID: "2", BlobID: "blob-pdf", Type: "application/pdf", Size: 1024, Name: strPtr("report.pdf")},
		},
		HasAttachment: true,
	}

	callCount := 0
	mockWithMultiDownload := &multiDownloadMock{
		mockClient: mockClient{email: email},
		downloads: map[string]string{
			"blob-pdf":    "PDF data",
			"blob-inline": "JPEG data",
		},
		callCount: &callCount,
	}

	tmpDir := t.TempDir()

	var out, stderr bytes.Buffer
	opts := emailDownloadOptions{all: true, dir: tmpDir, isTTY: neverInteractive}
	err := runEmailDownload(mockWithMultiDownload, &out, &stderr, "e1", "", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should have both the explicit attachment and the inline image
	data1, err := os.ReadFile(filepath.Join(tmpDir, "report.pdf"))
	if err != nil {
		t.Fatalf("report.pdf not created: %v", err)
	}
	if string(data1) != "PDF data" {
		t.Errorf("report.pdf = %q, want %q", string(data1), "PDF data")
	}

	data2, err := os.ReadFile(filepath.Join(tmpDir, "inline.jpg"))
	if err != nil {
		t.Fatalf("inline.jpg not created: %v", err)
	}
	if string(data2) != "JPEG data" {
		t.Errorf("inline.jpg = %q, want %q", string(data2), "JPEG data")
	}

	// Should download exactly 2 files (no duplicates from appearing in both textBody and htmlBody)
	if callCount != 2 {
		t.Errorf("expected 2 downloads, got %d", callCount)
	}
}

func TestGetDownloadableParts_DeduplicatesByBlobID(t *testing.T) {
	email := &jmap.Email{
		TextBody: []jmap.BodyPart{
			{PartID: "1", BlobID: "blob-text", Type: "text/plain"},
			{PartID: "2", BlobID: "blob-img", Type: "image/png", Name: strPtr("photo.png")},
		},
		HTMLBody: []jmap.BodyPart{
			{PartID: "3", BlobID: "blob-html", Type: "text/html"},
			{PartID: "2", BlobID: "blob-img", Type: "image/png", Name: strPtr("photo.png")},
		},
		Attachments: []jmap.BodyPart{
			{PartID: "4", BlobID: "blob-pdf", Type: "application/pdf", Name: strPtr("doc.pdf")},
		},
	}

	parts := getDownloadableParts(email)

	// Should have: blob-pdf (from Attachments) + blob-img (from TextBody/HTMLBody, deduplicated)
	if len(parts) != 2 {
		t.Fatalf("expected 2 parts, got %d: %+v", len(parts), parts)
	}

	blobIDs := map[string]bool{}
	for _, p := range parts {
		blobIDs[p.BlobID] = true
	}
	if !blobIDs["blob-pdf"] {
		t.Error("expected blob-pdf in parts")
	}
	if !blobIDs["blob-img"] {
		t.Error("expected blob-img in parts")
	}
}

func TestSanitizeFilename(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"simple", "file.txt", false},
		{"with spaces", "my file.pdf", false},
		{"path traversal", "../etc/passwd", true},
		{"forward slash", "dir/file.txt", true},
		{"backslash", "dir\\file.txt", true},
		{"double dot", "file..txt", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := sanitizeFilename(tt.input)
			if tt.wantErr && err == nil {
				t.Error("expected error")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}
