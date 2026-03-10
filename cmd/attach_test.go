package cmd

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shareup/fastmail/internal/jmap"
)

func TestDetectContentType_ByExtension(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		want     string
	}{
		{"pdf", "report.pdf", "application/pdf"},
		{"txt", "notes.txt", "text/plain; charset=utf-8"},
		{"jpg", "photo.jpg", "image/jpeg"},
		{"png", "image.png", "image/png"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			path := filepath.Join(tmpDir, tt.filename)
			if err := os.WriteFile(path, []byte("dummy content"), 0644); err != nil {
				t.Fatalf("failed to write file: %v", err)
			}

			f, err := os.Open(path)
			if err != nil {
				t.Fatalf("failed to open file: %v", err)
			}
			defer f.Close()

			ct, err := detectContentType(path, f)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if ct != tt.want {
				t.Errorf("content type = %q, want %q", ct, tt.want)
			}
		})
	}
}

func TestDetectContentType_UnknownExtension(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "data.zzzzunknown")
	if err := os.WriteFile(path, []byte("some random data"), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("failed to open file: %v", err)
	}
	defer f.Close()

	ct, err := detectContentType(path, f)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should fall back to content sniffing (text/plain for text content)
	if !strings.HasPrefix(ct, "text/plain") {
		t.Errorf("expected text/plain for text content, got: %q", ct)
	}
}

func TestUploadAttachments_Success(t *testing.T) {
	tmpDir := t.TempDir()
	path1 := filepath.Join(tmpDir, "file1.txt")
	path2 := filepath.Join(tmpDir, "file2.pdf")
	os.WriteFile(path1, []byte("hello"), 0644)
	os.WriteFile(path2, []byte("pdf data"), 0644)

	mock := &mockClient{
		uploadResponse: &jmap.BlobUploadResponse{
			BlobID: "B-uploaded",
			Type:   "text/plain",
			Size:   5,
		},
	}

	parts, err := uploadAttachments(mock, []string{path1, path2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(parts) != 2 {
		t.Fatalf("expected 2 parts, got %d", len(parts))
	}
	if parts[0].BlobID != "B-uploaded" {
		t.Errorf("blobID = %q, want %q", parts[0].BlobID, "B-uploaded")
	}
	if parts[0].Name == nil || *parts[0].Name != "file1.txt" {
		t.Errorf("name = %v, want %q", parts[0].Name, "file1.txt")
	}
}

func TestUploadAttachments_PathTraversal(t *testing.T) {
	_, err := uploadAttachments(&mockClient{}, []string{"../etc/passwd"})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "invalid file path") {
		t.Errorf("expected invalid path error, got: %v", err)
	}
}

func TestUploadAttachments_FileNotFound(t *testing.T) {
	_, err := uploadAttachments(&mockClient{}, []string{"/nonexistent/file.txt"})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "failed to open") {
		t.Errorf("expected open error, got: %v", err)
	}
}

func TestUploadAttachments_UploadError(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "file.txt")
	os.WriteFile(path, []byte("data"), 0644)

	mock := &mockClient{
		uploadErr: errors.New("upload failed"),
	}

	_, err := uploadAttachments(mock, []string{path})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "failed to upload") {
		t.Errorf("expected upload error, got: %v", err)
	}
}
