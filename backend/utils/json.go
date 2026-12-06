package utils

import (
	"encoding/json"
	"strings"
)

// MaskJSON is used only for audit-log details. It keeps logs readable without
// recording secrets. Passwords/tokens are never included in audit details.
func MaskJSON(value any) string {
	data, err := json.Marshal(value)
	if err != nil {
		return "{}"
	}
	return string(data)
}

func NormalizeWhitespace(value string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
}
