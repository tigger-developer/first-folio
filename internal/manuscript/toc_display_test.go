// ABOUTME: Rejects invalid contents typography before emitting Typst.
// ABOUTME: Exercises public configuration paths with isolated project files.
package manuscript

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRT099TOCDisplay(t *testing.T) {
	for _, bad := range []string{"leader: {size: 0em}", "leader: {spacing: -1pt}", "leader: {color: red}", "leader: {color: '#123456);panic()'}", "chapter-number: {gap: -1mm}", "chapter-number: {align: diagonal}"} {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "script.yaml"), "folio:\n  manuscript:\n    toc:\n      "+bad+"\n")
		if _, err := LoadConfig(dir, Options{}); err == nil || !strings.Contains(err.Error(), "folio.manuscript.toc.") {
			t.Errorf("%s: %v", bad, err)
		}
	}
}
