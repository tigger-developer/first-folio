//go:build folio_acceptance

// ABOUTME: Compare printed contents numbers with running headers at each destination.
package manuscript

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAT093ContentsPages(t *testing.T) {
	bin := buildFontCLI(t)
	for _, tc := range []struct {
		reset, format string
		want          []string
	}{
		{"first-part-or-chapter", "1", []string{"1", "2", "3"}},
		{"first-part-or-chapter", "I", []string{"I", "II", "III"}},
		{"never", "1", nil},
	} {
		t.Run(tc.reset+tc.format, func(t *testing.T) {
			dir := t.TempDir()
			input, out := filepath.Join(dir, "book.md"), filepath.Join(dir, "book.pdf")
			writeFile(t, input, "---\ntitle: Proof\n---\n# Foreword <!-- unnumbered --> <!-- layout: chapter -->\n\nOpening.\n\n# Journey\n\n## Departure\n\nBody.\n")
			writeFile(t, filepath.Join(dir, "script.yaml"), fmt.Sprintf(`folio:
  page-header: {enabled: true, format: "[page]", alt-format: "[page]"}
  manuscript:
    page-numbering: {body-reset: %s, body-format: "%s", frontmatter-format: i}
    toc: {enabled: true, include-parts: true, include-chapters: true}
    part: {show-name: true, page-break-before: true, skip-header: false}
    chapter: {show-name: true, page-break-before: true, skip-header: false}
`, tc.reset, tc.format))
			if msg, err := epubConvert(t, bin, dir, input, out); err != nil {
				t.Fatal(err, msg)
			}
			data, err := exec.Command("pdftotext", "-layout", out, "-").Output()
			if err != nil {
				t.Fatal(err)
			}
			pages := strings.Split(string(data), "\f")
			for i, name := range []string{"Foreword", "Journey", "Departure"} {
				var toc, header, want string
				for n, page := range pages {
					if !strings.Contains(strings.ToLower(page), strings.ToLower(name)) {
						continue
					}
					if strings.Contains(page, "Contents") {
						for _, line := range strings.Split(page, "\n") {
							if strings.Contains(strings.ToLower(line), strings.ToLower(name)) {
								fields := strings.Fields(line)
								toc = fields[len(fields)-1]
							}
						}
					} else {
						want = fmt.Sprint(n + 1)
						if tc.want != nil {
							want = tc.want[i]
						}
						header = strings.Fields(page)[0]
					}
				}
				if want == "" || header != want || toc != want {
					t.Errorf("%s contents=%q header=%q want=%q", name, toc, header, want)
				}
			}
		})
	}
}
