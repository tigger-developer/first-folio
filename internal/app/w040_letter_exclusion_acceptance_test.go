//go:build folio_acceptance

// ABOUTME: Exercises W040 through a newly built CLI across every script and manuscript output.
// ABOUTME: Verifies public continuation and the absence of private correspondence in final artefacts.
package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAT040_1ScriptOutputMatrixContainsNoEmbeddedLetters(t *testing.T) {
	w040RequireAcceptanceTools(t)
	binary := officeBuild(t)
	for _, format := range []string{"org", "md", "fountain", "typ", "pdf", "docx", "odt"} {
		t.Run(format, func(t *testing.T) {
			dir := t.TempDir()
			source := filepath.Join(dir, "combined.org")
			target := filepath.Join(dir, "script."+format)
			writeAppFile(t, source, w040ScriptAcceptanceSource())
			_, diagnostic, err := officeRun(t, binary, dir, officeEnv(t, t.TempDir(), nil), "convert", source, target)
			if err != nil {
				t.Fatalf("convert to %s: %v: %s", format, err, diagnostic)
			}
			text := w040AcceptanceText(t, target, format)
			public := []string{"PUBLIC-SCRIPT-BEFORE", "PUBLIC-SCRIPT-AFTER"}
			for _, marker := range public {
				if !strings.Contains(text, marker) {
					t.Errorf("%s missing public marker %q", format, marker)
				}
			}
			w040AssertMarkerOrder(t, text, format, public)
			for _, marker := range []string{"PRIVATE-LETTER-HEADING", "PRIVATE-LETTER-BODY", "PRIVATE-RECIPIENT", "PRIVATE-LETTER-NOTE", "PRIVATE-LETTER-KEYWORD", "[fn:private]"} {
				if strings.Contains(text, marker) {
					t.Errorf("%s leaked private marker %q", format, marker)
				}
			}
		})
	}
}

func TestAT040_2ManuscriptOutputMatrixContainsNoEmbeddedLetters(t *testing.T) {
	w040RequireAcceptanceTools(t)
	binary := officeBuild(t)
	for _, format := range []string{"typ", "pdf", "docx", "odt"} {
		t.Run(format, func(t *testing.T) {
			dir := t.TempDir()
			first := filepath.Join(dir, "01-first.org")
			second := filepath.Join(dir, "02-second.org")
			target := filepath.Join(dir, "manuscript."+format)
			writeAppFile(t, first, w040ManuscriptAcceptanceFirst())
			writeAppFile(t, second, w040ManuscriptAcceptanceSecond())
			_, diagnostic, err := officeRun(t, binary, dir, officeEnv(t, t.TempDir(), nil), "manuscript", first, second, target)
			if err != nil {
				t.Fatalf("manuscript to %s: %v: %s", format, err, diagnostic)
			}
			text := w040AcceptanceText(t, target, format)
			public := []string{"PUBLIC-MANUSCRIPT-FIRST", "PUBLIC-MANUSCRIPT-OPENING", "PUBLIC-MANUSCRIPT-SECOND"}
			for _, marker := range public {
				if !strings.Contains(text, marker) {
					t.Errorf("%s missing public marker %q", format, marker)
				}
			}
			w040AssertMarkerOrder(t, text, format, public)
			for _, marker := range []string{"PRIVATE-MANUSCRIPT-LETTER", "PRIVATE-MANUSCRIPT-RECIPIENT", "PRIVATE-MANUSCRIPT-NOTE", "PRIVATE-MANUSCRIPT-KEYWORD", "[fn:private]"} {
				if strings.Contains(text, marker) {
					t.Errorf("%s leaked private marker %q", format, marker)
				}
			}
		})
	}
}

func w040AssertMarkerOrder(t *testing.T, text, format string, markers []string) {
	t.Helper()
	previous := -1
	for _, marker := range markers {
		index := strings.Index(text, marker)
		if index < 0 {
			continue
		}
		if index <= previous {
			t.Errorf("%s public marker %q is out of order", format, marker)
		}
		previous = index
	}
}

func w040RequireAcceptanceTools(t *testing.T) {
	t.Helper()
	for _, tool := range []string{"typst", "pandoc", "pdftotext"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s unavailable: %v", tool, err)
		}
	}
}

func w040AcceptanceText(t *testing.T, target, format string) string {
	t.Helper()
	switch format {
	case "pdf":
		raw, err := exec.Command("pdftotext", "-layout", target, "-").CombinedOutput()
		if err != nil {
			t.Fatalf("pdftotext: %v: %s", err, raw)
		}
		return string(raw)
	case "docx", "odt":
		raw, err := os.ReadFile(target)
		if err != nil {
			t.Fatal(err)
		}
		return officeBody(t, officePackage(t, raw), format).text()
	default:
		raw, err := os.ReadFile(target)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
}

func w040ScriptAcceptanceSource() string {
	return `#+TITLE: W040 Script Matrix
* Letters first :letter:
#+PRIVATE: PRIVATE-LETTER-KEYWORD
** PRIVATE-LETTER-HEADING :subject:
PRIVATE-LETTER-BODY[fn:private]
*** PRIVATE-RECIPIENT :to:
[fn:private] PRIVATE-LETTER-NOTE
* ACT ONE
** Scene One
**** CÁIT
PUBLIC-SCRIPT-BEFORE
* More letters :draft:letter:
PRIVATE-LETTER-BODY
* ACT TWO
** Scene Two
**** CÁIT
PUBLIC-SCRIPT-AFTER
`
}

func w040ManuscriptAcceptanceFirst() string {
	return `#+TITLE: W040 Manuscript Matrix
* PART ONE
** Chapter One
PUBLIC-MANUSCRIPT-FIRST
* Submission letters :letter:
#+PRIVATE: PRIVATE-MANUSCRIPT-KEYWORD
** Private subject :subject:
PRIVATE-MANUSCRIPT-LETTER[fn:private]
*** PRIVATE-MANUSCRIPT-RECIPIENT :to:
[fn:private] PRIVATE-MANUSCRIPT-NOTE
`
}

func w040ManuscriptAcceptanceSecond() string {
	return `PUBLIC-MANUSCRIPT-OPENING
* PART TWO
** Chapter Two
PUBLIC-MANUSCRIPT-SECOND
`
}
