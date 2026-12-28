// Package userpath implements the installer's opt-in user PATH update.
package userpath

import "strings"

// The comparison deliberately does not expand variables or resolve links.
func installerWindowsPathValue(existing, dir string) (string, bool) {
	key := func(s string) string { return strings.TrimRight(strings.ReplaceAll(s, "/", "\\"), "\\") }
	for _, entry := range strings.Split(existing, ";") {
		if strings.EqualFold(key(entry), key(dir)) {
			return existing, false
		}
	}
	sep := ";"
	if existing == "" || strings.HasSuffix(existing, ";") {
		sep = ""
	}
	return existing + sep + dir, true
}
