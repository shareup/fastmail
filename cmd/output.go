package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// OutputFormat represents the output format for commands.
type OutputFormat string

const (
	FormatAuto  OutputFormat = "auto"
	FormatPlain OutputFormat = "plain"
	FormatTable OutputFormat = "table"
	FormatJSON  OutputFormat = "json"
	FormatJSONL OutputFormat = "jsonl"
)

var (
	outputFormat string
	quiet        bool
	colorFlag    string
)

// resolveFormat returns the effective output format given the flag value
// and whether stdout is a TTY.
func resolveFormat(format string, isTTY func() bool) OutputFormat {
	switch OutputFormat(format) {
	case FormatPlain:
		return FormatPlain
	case FormatTable:
		return FormatTable
	case FormatJSON:
		return FormatJSON
	case FormatJSONL:
		return FormatJSONL
	default: // "auto" or empty
		if isTTY() {
			return FormatTable
		}
		return FormatPlain
	}
}

// colorEnabled returns whether color output should be used.
func colorEnabled(flag string) bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	switch flag {
	case "always":
		return true
	case "never":
		return false
	default: // "auto" or empty
		return isStdoutTerminal()
	}
}

// parseFields parses a comma-separated field string and validates against available fields.
func parseFields(fieldsStr string, available []string) ([]string, error) {
	if fieldsStr == "" {
		return nil, nil
	}
	rawFields := strings.Split(fieldsStr, ",")
	fields := make([]string, 0, len(rawFields))
	for _, f := range rawFields {
		f = strings.TrimSpace(f)
		if !contains(available, f) {
			return nil, fmt.Errorf("unknown field %q (available: %s)", f, strings.Join(available, ", "))
		}
		fields = append(fields, f)
	}
	return fields, nil
}

// contains checks if a string slice contains a value.
func contains(slice []string, value string) bool {
	for _, s := range slice {
		if s == value {
			return true
		}
	}
	return false
}

// writeJSON writes a value as indented JSON to the writer.
func writeJSON(out io.Writer, v interface{}) error {
	enc := newOutputJSONEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// writeJSONLine writes a single compact JSON value followed by a newline.
func writeJSONLine(out io.Writer, v interface{}) error {
	enc := newOutputJSONEncoder(out)
	return enc.Encode(v)
}

// writeJSONL writes each item in a slice as a single JSON line.
func writeJSONL(out io.Writer, items []map[string]interface{}) error {
	enc := newOutputJSONEncoder(out)
	for _, item := range items {
		if err := enc.Encode(item); err != nil {
			return err
		}
	}
	return nil
}

func newOutputJSONEncoder(out io.Writer) *json.Encoder {
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	return enc
}

// outputValueString converts a typed output value to a plain/table string.
func outputValueString(v interface{}) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case bool:
		return strconv.FormatBool(t)
	case int:
		return strconv.Itoa(t)
	case int64:
		return strconv.FormatInt(t, 10)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case []string:
		return strings.Join(t, ",")
	default:
		return fmt.Sprint(v)
	}
}

// writePlain writes items as tab-separated fields, one per line.
func writePlain(out io.Writer, rows [][]string) error {
	for _, row := range rows {
		fmt.Fprintln(out, strings.Join(row, "\t"))
	}
	return nil
}

// writeTable writes items as an aligned table with header.
func writeTable(out io.Writer, headers []string, rows [][]string) error {
	if len(rows) == 0 {
		return nil
	}

	// Calculate column widths
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len(h)
	}
	for _, row := range rows {
		for i, cell := range row {
			if i < len(widths) && len(cell) > widths[i] {
				widths[i] = len(cell)
			}
		}
	}

	// Write header
	if !noHeader {
		for i, h := range headers {
			if i > 0 {
				fmt.Fprint(out, "  ")
			}
			fmt.Fprintf(out, "%-*s", widths[i], strings.ToUpper(h))
		}
		fmt.Fprintln(out)
	}

	// Write rows
	for _, row := range rows {
		for i, cell := range row {
			if i > 0 {
				fmt.Fprint(out, "  ")
			}
			if i < len(widths) {
				fmt.Fprintf(out, "%-*s", widths[i], cell)
			} else {
				fmt.Fprint(out, cell)
			}
		}
		fmt.Fprintln(out)
	}
	return nil
}
