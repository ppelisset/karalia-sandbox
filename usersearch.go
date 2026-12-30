package sandbox

import "strings"

// NormalizeName trims the spaces around a user name and lowers its case.
func NormalizeName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}
