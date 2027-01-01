// ABOUTME: Checks manuscript title and subtitle line breaks through the public CLI.
// ABOUTME: Reads the direct PDF and independently compiled Typst output.
package app

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestManuscriptSubtitleLines(t *testing.T) {
	checkManuscriptLines(t, "subtitle", "title: Islands")
}

func TestManuscriptTitleLines(t *testing.T) {
	checkManuscriptLines(t, "title", "subtitle: Unbelieved")
}

func checkManuscriptLines(t *testing.T, role, other string) {
	t.Helper()
	bin := officeBuild(t)
	for _, tc := range []struct {
		name, settings, value, want string
	}{
		{"byline-first", "author-before-subtitle: true", "|\n  North Point\n  South Bay", "North Point\nSouth Bay"},
		{"default", "", "|-\n  North Point\n  South Bay", "North Point\nSouth Bay"},
		{"placed", role + ": {align: top-center}", `"North #1\nSouth #2"`, "North #1\nSouth #2"},
		{"folded", "", ">\n  North Point\n  South Bay", "North Point South Bay"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			source := "---\n" + other + "\nauthor: Writer\n" + role + ": " + tc.value + "\n---\n## Chapter\n\nBody.\n"
			src := proseSource(t, dir, "book.md", source)
			if tc.settings != "" {
				proseSource(t, dir, "script.yaml", "folio:\n  manuscript:\n    title-page:\n      "+tc.settings+"\n")
			}
			for _, ext := range []string{"pdf", "typ"} {
				out := filepath.Join(dir, "book."+ext)
				if _, msg, err := officeRun(t, bin, dir, officeEnv(t, dir, nil), "manuscript", src, out); err != nil {
					t.Fatalf("%s: %v %s", ext, err, msg)
				}
				pdf := out
				if ext == "typ" {
					pdf = filepath.Join(dir, "compiled.pdf")
					proseTool(t, "typst", "compile", "--font-path", "../../fonts", out, pdf)
				}
				text := proseTool(t, "pdftotext", "-layout", "-f", "1", "-l", "1", pdf, "-")
				lines := strings.Split(text, "\n")
				for i, line := range lines {
					lines[i] = strings.TrimSpace(line)
				}
				if strings.Count(strings.Join(lines, "\n"), tc.want) != 1 {
					t.Errorf("%s want %q once, got %q", ext, tc.want, text)
				}
			}
		})
	}
}
