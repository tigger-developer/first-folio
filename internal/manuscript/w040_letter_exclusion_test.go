// ABOUTME: Exercises W040 across multi-file Org manuscript Typst and native office preparation.
// ABOUTME: Ensures a letter at one file's end cannot suppress the following physical input.
package manuscript

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRT040_2ManuscriptRoutesFilterEachOrgInputIndependently(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir()
	first := filepath.Join(dir, "01-first.org")
	second := filepath.Join(dir, "02-second.org")
	writeW040ManuscriptFile(t, first, `#+TITLE: PUBLIC-MANUSCRIPT-TITLE
* PART ONE
** Chapter One
PUBLIC-FIRST-CHAPTER
*** Private notes :noexport:
NOEXPORT-PRIVATE
* Submission letters :letter:
#+AUTHOR: PRIVATE-LETTER-AUTHOR
** PRIVATE-LETTER-SUBJECT :subject:
PRIVATE-LETTER-BODY[fn:private]
[fn:private] PRIVATE-LETTER-NOTE
`)
	writeW040ManuscriptFile(t, second, `PUBLIC-SECOND-OPENING
* PART TWO
** Chapter Two
PUBLIC-SECOND-CHAPTER
`)

	typTarget := filepath.Join(dir, "manuscript.typ")
	if err := RunWithStreams([]string{first, second, typTarget}, io.Discard, io.Discard); err != nil {
		t.Fatalf("Typst manuscript: %v", err)
	}
	typst, err := os.ReadFile(typTarget)
	if err != nil {
		t.Fatal(err)
	}
	w040AssertManuscriptMarkers(t, string(typst), "Typst")

	docxTarget := filepath.Join(dir, "manuscript.docx")
	if err := RunWithStreams([]string{first, second, docxTarget}, io.Discard, io.Discard); err != nil {
		t.Fatalf("DOCX manuscript: %v", err)
	}
	docx, err := os.ReadFile(docxTarget)
	if err != nil {
		t.Fatal(err)
	}
	w040AssertManuscriptMarkers(t, w040ArchiveText(t, docx), "DOCX")
}

func writeW040ManuscriptFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func w040AssertManuscriptMarkers(t *testing.T, text, format string) {
	t.Helper()
	for _, marker := range []string{"PUBLIC-FIRST-CHAPTER", "PUBLIC-SECOND-OPENING", "PUBLIC-SECOND-CHAPTER"} {
		if !strings.Contains(text, marker) {
			t.Errorf("%s missing public marker %q", format, marker)
		}
	}
	for _, marker := range []string{"PRIVATE-LETTER-AUTHOR", "PRIVATE-LETTER-SUBJECT", "PRIVATE-LETTER-BODY", "PRIVATE-LETTER-NOTE", "NOEXPORT-PRIVATE"} {
		if strings.Contains(text, marker) {
			t.Errorf("%s leaked private marker %q", format, marker)
		}
	}
}

func w040ArchiveText(t *testing.T, raw []byte) string {
	t.Helper()
	reader, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	for _, file := range reader.File {
		if !strings.HasSuffix(file.Name, ".xml") {
			continue
		}
		stream, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, readErr := io.ReadAll(stream)
		closeErr := stream.Close()
		if readErr != nil {
			t.Fatal(readErr)
		}
		if closeErr != nil {
			t.Fatal(closeErr)
		}
		out.Write(data)
	}
	return out.String()
}
