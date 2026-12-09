//go:build folio_acceptance

// ABOUTME: Exercises W085 through a newly built CLI and the real PDF toolchain.
// ABOUTME: Verifies complete actor copies, visible highlighting and batch preservation.
package app

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func TestAT085_1PublicConversionProducesActorCopySet(t *testing.T) {
	requireW073Tools(t)
	binary := officeBuild(t)
	dir := t.TempDir()
	source := filepath.Join(dir, "audition.org")
	target := filepath.Join(dir, "audition.pdf")
	copies := filepath.Join(dir, "character-pdfs")
	writeAppFile(t, source, `#+TITLE: Original Title
#+SUBTITLE: Original Subtitle
* CHARACTERS
| ALICE (ALLY) | Lead |
| BOB | Friend |
| DORA | Silent witness |
* ACT ONE
** Scene One
*** DORA crosses.
*** A door closes.
**** ALICE (quietly)
ALICE-ONLY-LINE
**** BOB
BOB-ONLY-LINE
**** ALICE and BOB
COMPOUND-LINE
**** ALL
COLLECTIVE-ALL-LINE
**** EVERYONE
COLLECTIVE-EVERYONE-LINE
*** FINAL-MARKER
`)
	writeAppFile(t, filepath.Join(dir, "script.yaml"), "folio:\n  page-header:\n    enabled: true\n    format: '[title] | [character]'\n")
	cmd := exec.Command(binary, "convert", source, target, "--character-pdfs", copies)
	cmd.Env = officeEnv(t, dir, nil)
	if raw, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("actor conversion: %v\n%s", err, raw)
	}
	entries, err := os.ReadDir(copies)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	wantNames := []string{"audition-alice.pdf", "audition-bob.pdf", "audition-dora.pdf"}
	if strings.Join(names, "|") != strings.Join(wantNames, "|") {
		t.Fatalf("actor files=%v", names)
	}
	paths := append([]string{target}, filepath.Join(copies, names[0]), filepath.Join(copies, names[1]), filepath.Join(copies, names[2]))
	for index, path := range paths {
		text := w085PDFText(t, path)
		for _, marker := range []string{"ALICE-ONLY-LINE", "BOB-ONLY-LINE", "COMPOUND-LINE", "COLLECTIVE-ALL-LINE", "COLLECTIVE-EVERYONE-LINE", "FINAL-MARKER"} {
			if !strings.Contains(text, marker) {
				t.Errorf("%s lost %s", path, marker)
			}
		}
		pixels := yellowHighlightPixels(rasterW073Page(t, path, 3))
		if index == 0 && pixels != 0 {
			t.Errorf("ordinary PDF has %d actor-highlight pixels", pixels)
		}
		if index > 0 && pixels < 20 {
			t.Errorf("actor PDF %s has %d highlight pixels", path, pixels)
		}
	}
	for _, tc := range []struct{ file, title string }{{"audition-alice.pdf", "ALICE"}, {"audition-bob.pdf", "BOB"}, {"audition-dora.pdf", "DORA"}} {
		text := w085PDFText(t, filepath.Join(copies, tc.file))
		compact := strings.ReplaceAll(strings.Join(strings.Fields(text), ""), "·", "")
		if !strings.Contains(text, tc.title) || !strings.Contains(text, "Original Title: Original Subtitle") || !strings.Contains(compact, "OriginalTitle|"+tc.title) {
			t.Errorf("%s actor identity projection missing:\n%s", tc.file, text)
		}
	}
}

func TestAT085_2FailedBatchesPreserveExistingOutput(t *testing.T) {
	binary := officeBuild(t)
	for _, tc := range []struct{ name, source, config string }{
		{"slug collision", "* CHARACTERS\n| ÁINE | A |\n| AINE | B |\n* ACT\n** Scene\n**** ÁINE\nLine.\n", ""},
		{"render failure", "* CHARACTERS\n| ALICE | A |\n* ACT\n** Scene\n**** ALICE\nLine.\n", "folio:\n  margin: impossible\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			source := filepath.Join(dir, "play.org")
			target := filepath.Join(dir, "play.pdf")
			copies := filepath.Join(dir, "copies")
			writeAppFile(t, source, tc.source)
			writeAppFile(t, target, "TARGET-SENTINEL")
			if err := os.Mkdir(copies, 0o755); err != nil {
				t.Fatal(err)
			}
			existing := filepath.Join(copies, "play-alice.pdf")
			writeAppFile(t, existing, "ACTOR-SENTINEL")
			if tc.config != "" {
				writeAppFile(t, filepath.Join(dir, "script.yaml"), tc.config)
			}
			cmd := exec.Command(binary, "convert", source, target, "--character-pdfs", copies)
			cmd.Env = officeEnv(t, dir, nil)
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			if err := cmd.Run(); err == nil || stderr.Len() == 0 || stdout.Len() != 0 {
				t.Fatalf("err=%v stdout=%q stderr=%q", err, stdout.String(), stderr.String())
			}
			if readAppFile(t, target) != "TARGET-SENTINEL" || readAppFile(t, existing) != "ACTOR-SENTINEL" {
				t.Fatal("failed batch replaced sentinel output")
			}
			staging, err := filepath.Glob(filepath.Join(copies, ".folio-*"))
			if err != nil || len(staging) != 0 {
				t.Fatalf("staging remains: %v %v", staging, err)
			}
		})
	}
	dir := t.TempDir()
	source := filepath.Join(dir, "play.org")
	target := filepath.Join(dir, "play.pdf")
	invalidRoot := filepath.Join(dir, "not-directory")
	writeAppFile(t, source, "* ACT\n** Scene\n**** ALICE\nLine.\n")
	writeAppFile(t, target, "TARGET-SENTINEL")
	writeAppFile(t, invalidRoot, "occupied")
	cmd := exec.Command(binary, "convert", source, target, "--character-pdfs", invalidRoot)
	cmd.Env = officeEnv(t, dir, nil)
	raw, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(raw), invalidRoot) || readAppFile(t, target) != "TARGET-SENTINEL" || readAppFile(t, invalidRoot) != "occupied" {
		t.Fatalf("invalid root err=%v output=%q", err, raw)
	}
}

func w085PDFText(t *testing.T, path string) string {
	t.Helper()
	raw, err := exec.Command("pdftotext", "-layout", path, "-").CombinedOutput()
	if err != nil {
		t.Fatalf("pdftotext %s: %v: %s", path, err, raw)
	}
	return string(raw)
}
