// ABOUTME: Protects the front matter margin override and fallback.
// ABOUTME: Rejects invalid page geometry before output publication.
package manuscript

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRT098FrontMargin(t *testing.T) {
	for _, value := range []string{"-1mm", "bogus", "110mm", "20%", "12pt);panic()"} {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "script.yaml"), "folio:\n  manuscript:\n    page: a4\n    frontmatter: {margin: '"+value+"'}\n")
		if _, err := LoadConfig(dir, Options{}); err == nil || !strings.Contains(err.Error(), "frontmatter.margin") {
			t.Errorf("%s: %v", value, err)
		}
	}
}
