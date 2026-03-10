package cmd

import (
	"fmt"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/shareup/fastmail/internal/jmap"
)

// uploadAttachments uploads files and returns BodyParts with blob metadata.
func uploadAttachments(client JMAPClient, paths []string) ([]jmap.BodyPart, error) {
	var parts []jmap.BodyPart
	for _, path := range paths {
		part, err := uploadSingleAttachment(client, path)
		if err != nil {
			return nil, err
		}
		parts = append(parts, part)
	}
	return parts, nil
}

func uploadSingleAttachment(client JMAPClient, path string) (jmap.BodyPart, error) {
	if strings.Contains(path, "..") {
		return jmap.BodyPart{}, fmt.Errorf("invalid file path: %q", path)
	}

	f, err := os.Open(path)
	if err != nil {
		return jmap.BodyPart{}, fmt.Errorf("failed to open file %q: %w", path, err)
	}
	defer f.Close()

	contentType, err := detectContentType(path, f)
	if err != nil {
		return jmap.BodyPart{}, err
	}

	// Reset file position after content detection
	if _, err := f.Seek(0, 0); err != nil {
		return jmap.BodyPart{}, fmt.Errorf("failed to seek file: %w", err)
	}

	resp, err := client.UploadBlob(f, contentType)
	if err != nil {
		return jmap.BodyPart{}, fmt.Errorf("failed to upload %q: %w", path, err)
	}

	name := filepath.Base(path)
	return jmap.BodyPart{
		BlobID: resp.BlobID,
		Type:   resp.Type,
		Size:   resp.Size,
		Name:   &name,
	}, nil
}

// detectContentType determines the MIME type of a file.
// Tries extension-based detection first, then falls back to content sniffing.
func detectContentType(path string, f *os.File) (string, error) {
	ext := filepath.Ext(path)
	if ext != "" {
		if ct := mime.TypeByExtension(ext); ct != "" {
			return ct, nil
		}
	}

	// Fall back to content sniffing
	buf := make([]byte, 512)
	n, err := f.Read(buf)
	if err != nil {
		return "application/octet-stream", nil
	}

	return http.DetectContentType(buf[:n]), nil
}
