package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestSchemaCommand_EmailSend(t *testing.T) {
	root := NewRootCmd()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs([]string{"schema", "email", "send"})

	err := root.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, `"type": "object"`) {
		t.Errorf("expected JSON schema output, got: %q", output)
	}
	if !strings.Contains(output, `"subject"`) {
		t.Errorf("expected schema to contain 'subject', got: %q", output)
	}
}

func TestSchemaCommand_TodoCreateAlias(t *testing.T) {
	root := NewRootCmd()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs([]string{"schema", "task", "create"})

	err := root.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, `"summary"`) || !strings.Contains(output, `"percentComplete"`) {
		t.Errorf("expected todo schema output, got: %q", output)
	}
}

func TestSchemaCommand_NoSchemaFlag(t *testing.T) {
	root := NewRootCmd()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs([]string{"schema", "email", "list"})

	err := root.Execute()
	if err == nil {
		t.Fatal("expected error for command without --schema")
	}
	if !strings.Contains(err.Error(), "does not support --schema") {
		t.Errorf("expected 'does not support --schema' error, got: %v", err)
	}
}

func TestSchemaCommand_UnknownCommand(t *testing.T) {
	root := NewRootCmd()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs([]string{"schema", "nonexistent"})

	err := root.Execute()
	if err == nil {
		t.Fatal("expected error for unknown command")
	}
	if !strings.Contains(err.Error(), "unknown command") {
		t.Errorf("expected 'unknown command' error, got: %v", err)
	}
}

func TestSchemaCommand_NoArgs(t *testing.T) {
	root := NewRootCmd()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs([]string{"schema"})

	err := root.Execute()
	if err == nil {
		t.Fatal("expected error when no command specified")
	}
}
