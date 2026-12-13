// ABOUTME: Exercises display casing in actual PDF and editable document output.
// ABOUTME: Checks a mixed-case name and a nested code role under uppercase prose.
package manuscript

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestManuscriptDisplayCase(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "book.md")
	writeFile(t, input, "---\ntitle: Mixed Title\nauthor: Taḋg Paul\nfolio:\n  mono:\n    font: {case: as-written}\n  manuscript:\n    font: {case: upper}\n    title-page:\n      title:\n        font: {case: lower}\n---\n# Part One\n\n## Chapter\n\nOrdinary `MyCode`.\n")
	bin := buildFontCLI(t)
	for _, format := range []string{"pdf", "docx", "odt"} {
		t.Run(format, func(t *testing.T) {
			output := filepath.Join(dir, "book."+format)
			if msg, err := epubConvert(t, bin, dir, input, output); err != nil {
				t.Fatalf("%v: %s", err, msg)
			}
			switch format {
			case "pdf":
				data, err := exec.Command("pdftotext", "-layout", output, "-").Output()
				if err != nil {
					t.Fatal(err)
				}
				for _, probe := range []string{"mixed title", "TAḊG PAUL", "ORDINARY", "MyCode"} {
					if !strings.Contains(string(data), probe) {
						t.Errorf("missing %q in %s", probe, data)
					}
				}
			case "docx":
				text := string(logoMembers(t, output)["word/document.xml"])
				for _, probe := range []string{"mixed title", "TAḊG PAUL", "ORDINARY", "MyCode"} {
					if !strings.Contains(text, probe) {
						t.Errorf("missing %q", probe)
					}
				}
			case "odt":
				styles := string(logoMembers(t, output)["styles.xml"])
				for _, mode := range []string{"uppercase", "lowercase", "none"} {
					if !strings.Contains(styles, `fo:text-transform="`+mode+`"`) {
						t.Errorf("missing %s style", mode)
					}
				}
			}
		})
	}
}
