//go:build folio_acceptance

// ABOUTME: Verifies printed lines in a single copyright credit.
// ABOUTME: Compares quoted YAML and literal blocks with a separate paragraph.
package manuscript

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAT101CreditLines(t *testing.T) {
	bin := buildFontCLI(t)
	dir := t.TempDir()
	input, out := filepath.Join(dir, "book.md"), filepath.Join(dir, "book.pdf")
	writeFile(t, input, "# Part\n\n## Chapter\n\nBody\n")
	for _, credit := range []string{"\"Alpha\\nBravo\\nCharlie\"", "|-\n          Alpha\n          Bravo\n          Charlie"} {
		writeFile(t, filepath.Join(dir, "script.yaml"), "folio:\n  manuscript:\n    title-page: {enabled: false}\n    copyright:\n      enabled: true\n      align: left\n      separator: \"\"\n      block-spacing: 3em\n      credits:\n        - "+credit+"\n        - Delta\n")
		if msg, err := epubConvert(t, bin, dir, input, out); err != nil {
			t.Fatal(err, msg)
		}
		text := commandOutput(t, exec.Command("pdftotext", "-layout", out, "-"))
		if !strings.Contains(text, "Alpha\nBravo\nCharlie\n\n") || !strings.Contains(text, "Delta") || strings.Contains(text, "———") {
			t.Errorf("credit %q produced %.160s", credit, text)
		}
	}
}
