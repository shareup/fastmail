package caldav

import "testing"

func TestNormalizeAddressBookCreateName(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantDisplay string
		wantSlug    string
		wantErr     bool
	}{
		{name: "simple", input: "Team Contacts", wantDisplay: "Team Contacts", wantSlug: "team-contacts"},
		{name: "trims spaces", input: "  Team   Contacts  ", wantDisplay: "Team Contacts", wantSlug: "team-contacts"},
		{name: "empty", input: "", wantErr: true},
		{name: "path traversal", input: "../Team", wantErr: true},
		{name: "slash", input: "Team/Contacts", wantErr: true},
		{name: "query", input: "Team?x=1", wantErr: true},
		{name: "fragment", input: "Team#frag", wantErr: true},
		{name: "percent", input: "Team%252e", wantErr: true},
		{name: "control", input: "Team\nContacts", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotDisplay, gotSlug, err := NormalizeAddressBookCreateName(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NormalizeAddressBookCreateName() error = %v, wantErr %v", err, tt.wantErr)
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
