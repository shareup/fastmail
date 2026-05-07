package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestRootCommand(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantOutput string
		wantErr    bool
	}{
		{
			name:       "help flag shows usage",
			args:       []string{"--help"},
			wantOutput: "fastmail is a command-line interface",
			wantErr:    false,
		},
		{
			name:       "version command",
			args:       []string{"version"},
			wantOutput: "dev",
			wantErr:    false,
		},
		{
			name:       "version --full",
			args:       []string{"version", "--full"},
			wantOutput: "version: dev",
			wantErr:    false,
		},
		{
			name:       "email --help succeeds",
			args:       []string{"email", "--help"},
			wantOutput: "email",
			wantErr:    false,
		},
		{
			name:       "mail alias --help succeeds",
			args:       []string{"mail", "--help"},
			wantOutput: "email",
			wantErr:    false,
		},
		{
			name:       "calendar --help succeeds",
			args:       []string{"calendar", "--help"},
			wantOutput: "calendar",
			wantErr:    false,
		},
		{
			name:       "cal alias --help succeeds",
			args:       []string{"cal", "--help"},
			wantOutput: "calendar",
			wantErr:    false,
		},
		{
			name:       "todo --help succeeds",
			args:       []string{"todo", "--help"},
			wantOutput: "todo",
			wantErr:    false,
		},
		{
			name:       "task alias --help succeeds",
			args:       []string{"task", "--help"},
			wantOutput: "todo",
			wantErr:    false,
		},
		{
			name:       "contacts --help succeeds",
			args:       []string{"contacts", "--help"},
			wantOutput: "contacts",
			wantErr:    false,
		},
		{
			name:       "contact alias --help succeeds",
			args:       []string{"contact", "--help"},
			wantOutput: "contacts",
			wantErr:    false,
		},
		{
			name:       "address-book --help succeeds",
			args:       []string{"address-book", "--help"},
			wantOutput: "address-book",
			wantErr:    false,
		},
		{
			name:       "ab alias --help succeeds",
			args:       []string{"ab", "--help"},
			wantOutput: "address-book",
			wantErr:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := NewRootCmd()
			buf := new(bytes.Buffer)
			cmd.SetOut(buf)
			cmd.SetErr(buf)
			cmd.SetArgs(tt.args)

			err := cmd.Execute()

			if (err != nil) != tt.wantErr {
				t.Errorf("Execute() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			output := buf.String()
			if tt.wantOutput != "" && !strings.Contains(output, tt.wantOutput) {
				t.Errorf("Execute() output = %q, want to contain %q", output, tt.wantOutput)
			}
		})
	}
}
