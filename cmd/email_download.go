package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/shareup/fastmail/internal/jmap"
	"github.com/spf13/cobra"
)

// emailDownloadOptions holds options for the email download command.
type emailDownloadOptions struct {
	file     string
	dir      string
	all      bool
	index    int
	indexSet bool
	isTTY    func() bool
}

var emailDownloadCmd = &cobra.Command{
	Use:   "download <email-id> [attachment-name]",
	Short: "Download email attachments",
	Long:  `Download one or more attachments from an email.`,
	Args:  cobra.RangeArgs(1, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newJMAPClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		file, _ := cmd.Flags().GetString("file")
		dir, _ := cmd.Flags().GetString("dir")
		all, _ := cmd.Flags().GetBool("all")
		index, _ := cmd.Flags().GetInt("index")
		indexSet := cmd.Flags().Changed("index")
		var name string
		if len(args) > 1 {
			name = args[1]
		}
		opts := emailDownloadOptions{
			file:     file,
			dir:      dir,
			all:      all,
			index:    index,
			indexSet: indexSet,
			isTTY:    isStdoutTerminal,
		}
		return runEmailDownload(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], name, opts)
	},
}

// getDownloadableParts collects all downloadable parts from an email by combining
// explicit attachments and non-text inline parts from TextBody/HTMLBody.
// Results are deduplicated by BlobID.
func getDownloadableParts(email *jmap.Email) []jmap.BodyPart {
	seen := make(map[string]bool)
	var parts []jmap.BodyPart

	// Start with explicit attachments
	for _, att := range email.Attachments {
		if !seen[att.BlobID] {
			seen[att.BlobID] = true
			parts = append(parts, att)
		}
	}

	// Add non-text parts from TextBody and HTMLBody (inline images, etc.)
	for _, bodyParts := range [][]jmap.BodyPart{email.TextBody, email.HTMLBody} {
		for _, part := range bodyParts {
			if !seen[part.BlobID] && !strings.HasPrefix(part.Type, "text/") {
				seen[part.BlobID] = true
				parts = append(parts, part)
			}
		}
	}

	return parts
}

// runEmailDownload is the testable implementation of email download.
func runEmailDownload(client JMAPClient, out, stderr io.Writer, emailID, name string, opts emailDownloadOptions) error {
	email, err := client.GetEmail(emailID, nil)
	if err != nil {
		return fmt.Errorf("failed to get email: %w", err)
	}
	if email == nil {
		return fmt.Errorf("email %s not found", emailID)
	}

	parts := getDownloadableParts(email)

	if len(parts) == 0 {
		return fmt.Errorf("email has no attachments")
	}

	if opts.all {
		if opts.dir == "" {
			return fmt.Errorf("--all requires --dir")
		}
		return downloadAllAttachments(client, stderr, parts, opts.dir)
	}

	// Select a single attachment
	att, err := selectAttachment(parts, name, opts)
	if err != nil {
		return err
	}

	attName := "(unnamed)"
	if att.Name != nil {
		attName = *att.Name
	}

	// Determine destination
	if opts.file != "" {
		return downloadToFile(client, att, opts.file)
	}
	if opts.dir != "" {
		if att.Name == nil {
			return fmt.Errorf("attachment has no name; use --file to specify output path")
		}
		safeName, err := sanitizeFilename(*att.Name)
		if err != nil {
			return err
		}
		return downloadToFile(client, att, filepath.Join(opts.dir, safeName))
	}

	// Default: stdout
	if opts.isTTY() && !strings.HasPrefix(att.Type, "text/") {
		return fmt.Errorf("binary content (%s); use --file, --dir, or redirect stdout\nHint: fastmail email download %s %s --file %s", att.Type, email.ID, attName, attName)
	}

	body, err := client.DownloadBlob(att.BlobID, attName, att.Type)
	if err != nil {
		return fmt.Errorf("failed to download attachment: %w", err)
	}
	defer body.Close()

	_, err = io.Copy(out, body)
	return err
}

func selectAttachment(parts []jmap.BodyPart, name string, opts emailDownloadOptions) (*jmap.BodyPart, error) {
	if name != "" {
		for i := range parts {
			att := &parts[i]
			if att.Name != nil && *att.Name == name {
				return att, nil
			}
		}
		return nil, fmt.Errorf("attachment %q not found", name)
	}

	if opts.indexSet {
		if opts.index < 0 || opts.index >= len(parts) {
			return nil, fmt.Errorf("attachment index %d out of range (0-%d)", opts.index, len(parts)-1)
		}
		return &parts[opts.index], nil
	}

	if len(parts) == 1 {
		return &parts[0], nil
	}

	// Multiple attachments, no selector
	var sb strings.Builder
	fmt.Fprintf(&sb, "email has %d attachments; specify one:\n", len(parts))
	for i, att := range parts {
		attName := "(unnamed)"
		if att.Name != nil {
			attName = *att.Name
		}
		fmt.Fprintf(&sb, "  [%d] %s (%s, %d bytes)\n", i, attName, att.Type, att.Size)
	}
	fmt.Fprintf(&sb, "Use a name or --index to select one, or --all --dir to download all")
	return nil, fmt.Errorf("%s", sb.String())
}

func downloadAllAttachments(client JMAPClient, stderr io.Writer, parts []jmap.BodyPart, dir string) error {
	for _, att := range parts {
		if att.Name == nil {
			return fmt.Errorf("attachment has no name; cannot auto-name files")
		}
		safeName, err := sanitizeFilename(*att.Name)
		if err != nil {
			return err
		}
		path := filepath.Join(dir, safeName)
		if err := downloadToFile(client, &att, path); err != nil {
			return err
		}
		fmt.Fprintf(stderr, "Saved %s\n", path)
	}
	return nil
}

func downloadToFile(client JMAPClient, att *jmap.BodyPart, path string) error {
	name := "(unnamed)"
	if att.Name != nil {
		name = *att.Name
	}

	body, err := client.DownloadBlob(att.BlobID, name, att.Type)
	if err != nil {
		return fmt.Errorf("failed to download attachment: %w", err)
	}
	defer body.Close()

	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer f.Close()

	_, err = io.Copy(f, body)
	return err
}

func sanitizeFilename(name string) (string, error) {
	if strings.Contains(name, "..") {
		return "", fmt.Errorf("invalid filename: %q", name)
	}
	if strings.ContainsAny(name, "/\\") {
		return "", fmt.Errorf("invalid filename: %q", name)
	}
	return name, nil
}

func init() {
	emailDownloadCmd.Flags().String("file", "", "save to specific file path")
	emailDownloadCmd.Flags().String("dir", "", "save to directory using original filename")
	emailDownloadCmd.Flags().Bool("all", false, "download all attachments (requires --dir)")
	emailDownloadCmd.Flags().Int("index", 0, "select attachment by index (0-based)")
	emailCmd.AddCommand(emailDownloadCmd)
}
