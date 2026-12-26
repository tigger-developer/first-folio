// ABOUTME: Exercises literal copyright labels through manuscript exports.
// ABOUTME: Checks the printed line and the corresponding editable and ebook paragraphs.
package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestISBNLabel(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	const number = "978-0-000000-00-2"
	for _, tc := range []struct{ name, field, want string }{
		{"default", "", "ISBN " + number},
		{"plain", "isbn-label: ISBN", "ISBN " + number},
		{"colon", "isbn-label: 'ISBN:'", "ISBN: " + number},
		{"custom", "isbn-label: ISBN-13", "ISBN-13 " + number},
		{"empty", "isbn-label: ''", number},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			input := proseSource(t, dir, "book.md", "---\ntitle: Book\nauthor: Writer\n---\n\n## Chapter\n\nText.\n")
			proseSource(t, dir, "script.yaml", "folio:\n  manuscript:\n    copyright:\n      enabled: true\n      isbn: '"+number+"'\n      "+tc.field+"\n")
			for _, ext := range []string{"pdf", "docx", "odt", "epub"} {
				t.Run(ext, func(t *testing.T) {
					dst := filepath.Join(dir, "book."+ext)
					if code, _, diag := runApp(t, "manuscript", input, dst); code != 0 {
						t.Fatal(diag)
					}
					var lines []string
					if ext == "pdf" {
						lines = strings.Split(proseTool(t, "pdftotext", dst, "-"), "\n")
					} else {
						raw, err := os.ReadFile(dst)
						if err != nil {
							t.Fatal(err)
						}
						for name, data := range officeFontMembers(t, raw) {
							if name == "word/document.xml" || name == "content.xml" || strings.HasSuffix(name, ".xhtml") {
								for _, p := range officeParseXML(t, data).all("p") {
									// ODT can anchor a text frame inside another paragraph.
									if len(p.all("p")) == 1 {
										lines = append(lines, p.text())
									}
								}
							}
						}
					}
					var found []string
					for _, line := range lines {
						if strings.Contains(line, number) {
							found = append(found, line)
						}
					}
					if len(found) != 1 || found[0] != tc.want {
						t.Errorf("ISBN lines %q, want %q", found, tc.want)
					}
				})
			}
		})
	}
}
