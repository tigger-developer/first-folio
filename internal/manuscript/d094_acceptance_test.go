//go:build folio_acceptance

// ABOUTME: Verify configured manuscript scene markers in exported documents.
package manuscript

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAT094SceneBreaks(t *testing.T) {
	bin := buildFontCLI(t)
	for format, src := range map[string]string{
		"md":  "---\ntitle: Proof\n---\n# Journey\n\n## Departure\n\nBefore\n\n***\n\nMiddle\n\n---\n\nMore\n\n___\n\nAfter\n",
		"org": "#+TITLE: Proof\n* Journey\n\n** Departure\n\nBefore\n\n-----\n\nMiddle\n\n_____\n\nMore\n\n-------\n\nAfter\n",
	} {
		dir := t.TempDir()
		input := filepath.Join(dir, "book."+format)
		writeFile(t, input, src)
		writeFile(t, filepath.Join(dir, "script.yaml"), "folio:\n  manuscript:\n    scene-break: {marker: XYZ}\n")
		for _, ext := range []string{"pdf", "docx", "odt", "epub"} {
			t.Run(format+"/"+ext, func(t *testing.T) {
				out := filepath.Join(dir, "book."+ext)
				if msg, err := epubConvert(t, bin, dir, input, out); err != nil {
					t.Fatal(err, msg)
				}
				var text string
				switch ext {
				case "pdf":
					data, err := exec.Command("pdftotext", out, "-").Output()
					if err != nil {
						t.Fatal(err)
					}
					text = string(data)
				case "epub":
					_, body, nav, _ := inspectEpub(t, out)
					if !strings.Contains(nav, "Departure") || strings.Count(body, `role="separator"`) != 3 {
						t.Error("expected chapter navigation and three semantic separators")
					}
					text = notocVisible(t, []byte("<book>"+stripEPUBDocuments(body)+"</book>"))
				case "docx":
					text = notocVisible(t, logoMembers(t, out)["word/document.xml"])
				case "odt":
					text = notocVisible(t, logoMembers(t, out)["content.xml"])
				}
				if strings.Count(text, "XYZ") != 3 {
					t.Errorf("want three scene markers, got %q", text)
				}
			})
		}
	}
}
