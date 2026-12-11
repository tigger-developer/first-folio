// ABOUTME: Expands user-supplied filesystem paths before resolving their base directory.
// ABOUTME: Leaves other variables and non-leading tildes literal.
package config

import (
	"os"
	"regexp"
	"strings"
)

var pathToken = regexp.MustCompile(`^~(/|$)|\$\{[^}]*\}|\$[A-Za-z_][A-Za-z0-9_]*`)

// ExpandPath performs a single substitution pass so directory names containing
// dollar signs are not themselves reinterpreted.
func ExpandPath(path string) string {
	return pathToken.ReplaceAllStringFunc(path, func(token string) string {
		switch token {
		case "~", "~/", "$HOME", "${HOME}":
			home, err := os.UserHomeDir()
			if err != nil {
				return token
			}
			if token == "~/" {
				return strings.TrimRight(home, "/") + "/"
			}
			return home
		case "$TMPDIR", "${TMPDIR}":
			return os.TempDir()
		default:
			return token
		}
	})
}
