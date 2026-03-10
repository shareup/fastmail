package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

// uploadResult holds the result of a blob upload with the filename added.
type uploadResult struct {
	BlobID string `json:"blobId"`
	Type   string `json:"type"`
	Name   string `json:"name"`
	Size   int    `json:"size"`
}

var emailUploadCmd = &cobra.Command{
	Use:   "upload <file> [file...]",
	Short: "Upload files as blobs",
	Long:  `Upload one or more files to Fastmail and output their blob metadata.`,
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newJMAPClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		opts := emailUploadOptions{
			format: resolveFormat(outputFormat, isStdoutTerminal),
			quiet:  quiet,
		}
		return runEmailUpload(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args, opts)
	},
}

// emailUploadOptions holds options for the email upload command.
type emailUploadOptions struct {
	format OutputFormat
	quiet  bool
}

// runEmailUpload is the testable implementation of email upload.
func runEmailUpload(client JMAPClient, out, stderr io.Writer, paths []string, opts emailUploadOptions) error {
	var results []uploadResult
	for _, path := range paths {
		if strings.Contains(path, "..") {
			return fmt.Errorf("invalid file path: %q", path)
		}

		f, err := os.Open(path)
		if err != nil {
			return fmt.Errorf("failed to open file %q: %w", path, err)
		}

		contentType, err := detectContentType(path, f)
		if err != nil {
			f.Close()
			return err
		}
		if _, err := f.Seek(0, 0); err != nil {
			f.Close()
			return fmt.Errorf("failed to seek file: %w", err)
		}

		resp, err := client.UploadBlob(f, contentType)
		f.Close()
		if err != nil {
			return fmt.Errorf("failed to upload %q: %w", path, err)
		}

		results = append(results, uploadResult{
			BlobID: resp.BlobID,
			Type:   resp.Type,
			Name:   filepath.Base(path),
			Size:   resp.Size,
		})
	}

	// Output results
	if opts.quiet {
		for _, r := range results {
			fmt.Fprintln(out, r.BlobID)
		}
		return nil
	}

	switch opts.format {
	case FormatJSON:
		if len(results) == 1 {
			return writeJSON(out, results[0])
		}
		return writeJSON(out, results)
	case FormatJSONL:
		for _, r := range results {
			if err := writeJSONLine(out, r); err != nil {
				return err
			}
		}
		return nil
	default:
		for _, r := range results {
			fmt.Fprintf(out, "%s\t%s\t%s\t%d\n", r.BlobID, r.Name, r.Type, r.Size)
		}
		return nil
	}
}

func init() {
	emailCmd.AddCommand(emailUploadCmd)
}
