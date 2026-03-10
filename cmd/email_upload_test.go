package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shareup/fastmail/internal/jmap"
)

func TestRunEmailUpload_SingleFile_Plain(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "file.txt")
	os.WriteFile(path, []byte("hello"), 0644)

	mock := &mockClient{
		uploadResponse: &jmap.BlobUploadResponse{
			BlobID: "B-up1",
			Type:   "text/plain; charset=utf-8",
			Size:   5,
		},
	}

	var out, stderr bytes.Buffer
	opts := emailUploadOptions{format: FormatPlain}
	err := runEmailUpload(mock, &out, &stderr, []string{path}, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "B-up1") {
		t.Errorf("expected blobID in output, got: %q", output)
	}
	if !strings.Contains(output, "file.txt") {
		t.Errorf("expected filename in output, got: %q", output)
	}
}

func TestRunEmailUpload_SingleFile_JSON(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "report.pdf")
	os.WriteFile(path, []byte("pdf data"), 0644)

	mock := &mockClient{
		uploadResponse: &jmap.BlobUploadResponse{
			BlobID: "B-up2",
			Type:   "application/pdf",
			Size:   8,
		},
	}

	var out, stderr bytes.Buffer
	opts := emailUploadOptions{format: FormatJSON}
	err := runEmailUpload(mock, &out, &stderr, []string{path}, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var result uploadResult
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatalf("failed to parse JSON: %v", err)
	}
	if result.BlobID != "B-up2" {
		t.Errorf("blobId = %q, want %q", result.BlobID, "B-up2")
	}
	if result.Name != "report.pdf" {
		t.Errorf("name = %q, want %q", result.Name, "report.pdf")
	}
}

func TestRunEmailUpload_SingleFile_Quiet(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "file.txt")
	os.WriteFile(path, []byte("data"), 0644)

	mock := &mockClient{
		uploadResponse: &jmap.BlobUploadResponse{
			BlobID: "B-quiet",
			Type:   "text/plain",
			Size:   4,
		},
	}

	var out, stderr bytes.Buffer
	opts := emailUploadOptions{quiet: true}
	err := runEmailUpload(mock, &out, &stderr, []string{path}, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if strings.TrimSpace(out.String()) != "B-quiet" {
		t.Errorf("expected only blobID, got: %q", out.String())
	}
}

func TestRunEmailUpload_MultipleFiles(t *testing.T) {
	tmpDir := t.TempDir()
	path1 := filepath.Join(tmpDir, "a.txt")
	path2 := filepath.Join(tmpDir, "b.txt")
	os.WriteFile(path1, []byte("aaa"), 0644)
	os.WriteFile(path2, []byte("bbb"), 0644)

	mock := &mockClient{
		uploadResponse: &jmap.BlobUploadResponse{
			BlobID: "B-multi",
			Type:   "text/plain; charset=utf-8",
			Size:   3,
		},
	}

	var out, stderr bytes.Buffer
	opts := emailUploadOptions{format: FormatPlain}
	err := runEmailUpload(mock, &out, &stderr, []string{path1, path2}, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d: %q", len(lines), out.String())
	}
}

func TestRunEmailUpload_FileNotFound(t *testing.T) {
	mock := &mockClient{}

	var out, stderr bytes.Buffer
	opts := emailUploadOptions{format: FormatPlain}
	err := runEmailUpload(mock, &out, &stderr, []string{"/nonexistent/file.txt"}, opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "failed to open") {
		t.Errorf("expected open error, got: %v", err)
	}
}

func TestRunEmailUpload_UploadError(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "file.txt")
	os.WriteFile(path, []byte("data"), 0644)

	mock := &mockClient{
		uploadErr: errors.New("upload failed"),
	}

	var out, stderr bytes.Buffer
	opts := emailUploadOptions{format: FormatPlain}
	err := runEmailUpload(mock, &out, &stderr, []string{path}, opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "upload") {
		t.Errorf("expected upload error, got: %v", err)
	}
}

func TestRunEmailUpload_PathTraversal(t *testing.T) {
	mock := &mockClient{}

	var out, stderr bytes.Buffer
	opts := emailUploadOptions{format: FormatPlain}
	err := runEmailUpload(mock, &out, &stderr, []string{"../etc/passwd"}, opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "invalid file path") {
		t.Errorf("expected invalid path error, got: %v", err)
	}
}

func TestRunEmailUpload_JSONLIsOneCompactObjectPerLine(t *testing.T) {
	tmpDir := t.TempDir()
	path1 := filepath.Join(tmpDir, "a.txt")
	path2 := filepath.Join(tmpDir, "b.txt")
	os.WriteFile(path1, []byte("aaa"), 0644)
	os.WriteFile(path2, []byte("bbb"), 0644)

	mock := &mockClient{
		uploadResponse: &jmap.BlobUploadResponse{
			BlobID: "B-jsonl",
			Type:   "text/plain; charset=utf-8",
			Size:   3,
		},
	}

	var out, stderr bytes.Buffer
	opts := emailUploadOptions{format: FormatJSONL}
	err := runEmailUpload(mock, &out, &stderr, []string{path1, path2}, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 JSONL lines, got %d: %q", len(lines), out.String())
	}

	for _, line := range lines {
		var got uploadResult
		if err := json.Unmarshal([]byte(line), &got); err != nil {
			t.Fatalf("line is not valid compact JSON: %v\nline: %q", err, line)
		}
		if got.BlobID != "B-jsonl" {
			t.Errorf("blobId = %q, want %q", got.BlobID, "B-jsonl")
		}
	}
}

func TestRunEmailUpload_JSONLDoesNotEscapeHTMLCharacters(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "a&b<1>.txt")
	os.WriteFile(path, []byte("aaa"), 0644)

	mock := &mockClient{
		uploadResponse: &jmap.BlobUploadResponse{
			BlobID: "B-jsonl",
			Type:   "text/plain; charset=utf-8",
			Size:   3,
		},
	}

	var out, stderr bytes.Buffer
	opts := emailUploadOptions{format: FormatJSONL}
	err := runEmailUpload(mock, &out, &stderr, []string{path}, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "a&b<1>.txt") {
		t.Fatalf("expected literal filename, got: %q", output)
	}
	if strings.Contains(output, `\u003c`) || strings.Contains(output, `\u003e`) || strings.Contains(output, `\u0026`) {
		t.Fatalf("expected JSONL output without HTML-style escapes, got: %q", output)
	}
}
