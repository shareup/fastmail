package caldav

import (
	"fmt"
	"strings"
	"unicode"
)

// NormalizeAddressBookCreateName validates a display name and returns the
// normalized display name plus the slug used for the CardDAV path.
func NormalizeAddressBookCreateName(name string) (string, string, error) {
	displayName := strings.TrimSpace(name)
	if displayName == "" {
		return "", "", fmt.Errorf("address book name cannot be empty")
	}
	if strings.Contains(displayName, "..") {
		return "", "", fmt.Errorf("address book name %q cannot contain \"..\"", displayName)
	}
	if strings.ContainsAny(displayName, `/\%?#`) {
		return "", "", fmt.Errorf("address book name %q contains reserved path characters", displayName)
	}
	if strings.IndexFunc(displayName, func(r rune) bool {
		return unicode.IsControl(r)
	}) >= 0 {
		return "", "", fmt.Errorf("address book name %q contains control characters", displayName)
	}

	displayName = strings.Join(strings.Fields(displayName), " ")
	slug := strings.ToLower(strings.Join(strings.Fields(displayName), "-"))
	if slug == "" || slug == "." || slug == ".." {
		return "", "", fmt.Errorf("address book name %q is not safe for path creation", displayName)
	}

	return displayName, slug, nil
}
