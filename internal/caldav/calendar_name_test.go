package caldav

import "testing"

func TestNormalizeCalendarCreateName(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantDisplay string
		wantSlug    string
		wantErr     bool
	}{
		{name: "simple", input: "Work", wantDisplay: "Work", wantSlug: "work"},
		{name: "collapse whitespace", input: "  Team   Calendar  ", wantDisplay: "Team Calendar", wantSlug: "team-calendar"},
		{name: "reject traversal", input: "../Work", wantErr: true},
		{name: "reject reserved", input: "Work/Personal", wantErr: true},
		{name: "reject percent", input: "Work%20", wantErr: true},
		{name: "reject empty", input: "   ", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotDisplay, gotSlug, err := NormalizeCalendarCreateName(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NormalizeCalendarCreateName() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if gotDisplay != tt.wantDisplay {
				t.Errorf("display = %q, want %q", gotDisplay, tt.wantDisplay)
			}
			if gotSlug != tt.wantSlug {
				t.Errorf("slug = %q, want %q", gotSlug, tt.wantSlug)
			}
		})
	}
}
