// ABOUTME: Preserves folio letter behaviour while W040 filters document modes.
// ABOUTME: Exercises recipient selection, substitutions, and play-content exclusion through the public command.
package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRT040_3DedicatedLetterGenerationRetainsContract(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir()
	source := filepath.Join(dir, "combined.org")
	writeAppFile(t, source, `#+TITLE: PUBLIC PLAY TITLE
#+AUTHOR: A. Writer
* ACT ONE
** Scene
**** CÁIT
PLAY-CONTENT-MUST-NOT-BECOME-LETTER
* Cover letters :letter:
** Submission of [title] :subject:
Dear [moniker] at [org]. LETTER-PUBLIC-BODY.
*** Yours sincerely :closing:
*** Editor / Example Theatre / Dublin :to:
**** Example Theatre :org:
**** Friend :moniker:
*** Other / Elsewhere :to:
**** Other Theatre :org:
**** Colleague :moniker:
* ACT TWO
PUBLIC-AFTER-LETTERS
`)
	status, _, stderr := runApp(t, "letter", source, "--format", "docx", "--dir", dir, "--prefix", "w040-count")
	if status != 0 {
		t.Fatalf("unfiltered letter status=%d stderr=%q", status, stderr)
	}
	for _, recipient := range []string{"example-theatre", "other-theatre"} {
		if _, err := os.Stat(filepath.Join(dir, "w040-count-"+recipient+".docx")); err != nil {
			t.Errorf("recipient output %q: %v", recipient, err)
		}
	}

	for _, format := range []string{"pdf", "docx", "odt"} {
		t.Run(format, func(t *testing.T) {
			if format == "pdf" {
				for _, tool := range []string{"typst", "pdftotext"} {
					if _, err := exec.LookPath(tool); err != nil {
						t.Skipf("%s is unavailable: %v", tool, err)
					}
				}
			}
			prefix := "w040-" + format
			status, stdout, stderr := runApp(t, "letter", source, "--format", format, "--to", "Example", "--dir", dir, "--prefix", prefix)
			if status != 0 {
				t.Fatalf("letter status=%d stdout=%q stderr=%q", status, stdout, stderr)
			}
			if stderr != "" && !strings.Contains(stderr, "not embedded") {
				t.Fatalf("unexpected letter diagnostic = %q", stderr)
			}
			target := filepath.Join(dir, prefix+"-example-theatre."+format)
			if !strings.Contains(stdout, target) {
				t.Fatalf("generated-path output = %q, want %q", stdout, target)
			}
			raw, err := os.ReadFile(target)
			if err != nil {
				t.Fatal(err)
			}
			var text string
			if format == "pdf" {
				textRaw, err := exec.Command("pdftotext", target, "-").CombinedOutput()
				if err != nil {
					t.Fatalf("pdftotext: %v: %s", err, textRaw)
				}
				text = string(textRaw)
			} else {
				text = officeBody(t, officePackage(t, raw), format).text()
			}
			for _, marker := range []string{"LETTER-PUBLIC-BODY", "Friend", "Example Theatre", "A. Writer"} {
				if !strings.Contains(text, marker) {
					t.Errorf("letter missing %q: %s", marker, text)
				}
			}
			for _, marker := range []string{"PLAY-CONTENT-MUST-NOT-BECOME-LETTER", "PUBLIC-AFTER-LETTERS", "Other Theatre"} {
				if strings.Contains(text, marker) {
					t.Errorf("letter unexpectedly contains %q: %s", marker, text)
				}
			}
		})
	}
}
