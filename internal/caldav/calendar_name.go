package caldav

import (
	"fmt"
	"strings"
	"unicode"
)

// NormalizeCalendarCreateName validates a display name and returns the
// normalized display name plus the slug used for the CalDAV path.
func NormalizeCalendarCreateName(name string) (string, string, error) {
	displayName := strings.TrimSpace(name)
	if displayName == "" {
		return "", "", fmt.Errorf("calendar name cannot be empty")
	}
	if strings.Contains(displayName, "..") {
		return "", "", fmt.Errorf("calendar name %q cannot contain \"..\"", displayName)
	}
	if strings.ContainsAny(displayName, `/\%?#`) {
		return "", "", fmt.Errorf("calendar name %q contains reserved path characters", displayName)
	}
	if strings.IndexFunc(displayName, func(r rune) bool {
		return unicode.IsControl(r)
	}) >= 0 {
		return "", "", fmt.Errorf("calendar name %q contains control characters", displayName)
	}

	displayName = strings.Join(strings.Fields(displayName), " ")
	slug := strings.ToLower(strings.Join(strings.Fields(displayName), "-"))
	if slug == "" || slug == "." || slug == ".." {
		return "", "", fmt.Errorf("calendar name %q is not safe for path creation", displayName)
	}

	return displayName, slug, nil
}
