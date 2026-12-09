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
	tests := []struct {
		name   string
		first  string
		second string
		keep   []string
		drop   []string
	}{
		{
			name: "end of first physical input",
			first: `#+TITLE: PUBLIC-MANUSCRIPT-TITLE
* PART ONE
** Chapter One
PUBLIC-FIRST-CHAPTER
* Submission letters :letter:
#+AUTHOR: PRIVATE-LETTER-AUTHOR
** PRIVATE-LETTER-SUBJECT :subject:
PRIVATE-LETTER-BODY[fn:private]
[fn:private] PRIVATE-LETTER-NOTE
`,
			second: `PUBLIC-SECOND-OPENING
* PART TWO
** Chapter Two
PUBLIC-SECOND-CHAPTER
`,
			keep: []string{"PUBLIC-MANUSCRIPT-TITLE", "PUBLIC-FIRST-CHAPTER", "PUBLIC-SECOND-OPENING", "PUBLIC-SECOND-CHAPTER"},
			drop: []string{"PRIVATE-LETTER-AUTHOR", "PRIVATE-LETTER-SUBJECT", "PRIVATE-LETTER-BODY", "PRIVATE-LETTER-NOTE"},
		},
		{
			name: "interleaved private and letter sections",
			first: `#+TITLE: PUBLIC-INTERLEAVED-TITLE
* PART ONE
** Chapter One
PUBLIC-INTERLEAVED-FIRST
*** Private notes :noexport:
NOEXPORT-PRIVATE
* Submission letters :letter:
#+SUBTITLE: PRIVATE-LETTER-METADATA
** PRIVATE-INTERLEAVED-SUBJECT :subject:
PRIVATE-INTERLEAVED-BODY[fn:private]

[fn:private] PRIVATE-INTERLEAVED-NOTE-FIRST
  PRIVATE-INTERLEAVED-NOTE-SECOND
* PART TWO
** Chapter Two
PUBLIC-RESUMED-AFTER-LETTER
`,
			second: `#+AUTHOR: PUBLIC-SECOND-AUTHOR
PUBLIC-INTERLEAVED-SECOND
`,
			keep: []string{"PUBLIC-INTERLEAVED-TITLE", "PUBLIC-INTERLEAVED-FIRST", "PUBLIC-RESUMED-AFTER-LETTER", "PUBLIC-SECOND-AUTHOR", "PUBLIC-INTERLEAVED-SECOND"},
			drop: []string{"NOEXPORT-PRIVATE", "PRIVATE-LETTER-METADATA", "PRIVATE-INTERLEAVED-SUBJECT", "PRIVATE-INTERLEAVED-BODY", "PRIVATE-INTERLEAVED-NOTE-FIRST", "PRIVATE-INTERLEAVED-NOTE-SECOND"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			dir := t.TempDir()
			first := filepath.Join(dir, "01-first.org")
			second := filepath.Join(dir, "02-second.org")
			writeW040ManuscriptFile(t, first, test.first)
			writeW040ManuscriptFile(t, second, test.second)

			typTarget := filepath.Join(dir, "manuscript.typ")
			if err := RunWithStreams([]string{first, second, typTarget}, io.Discard, io.Discard); err != nil {
				t.Fatalf("Typst manuscript: %v", err)
			}
			typst, err := os.ReadFile(typTarget)
			if err != nil {
				t.Fatal(err)
			}
			w040AssertManuscriptMarkers(t, string(typst), "Typst", test.keep, test.drop)

			docxTarget := filepath.Join(dir, "manuscript.docx")
			if err := RunWithStreams([]string{first, second, docxTarget}, io.Discard, io.Discard); err != nil {
				t.Fatalf("DOCX manuscript: %v", err)
			}
			docx, err := os.ReadFile(docxTarget)
			if err != nil {
				t.Fatal(err)
			}
			w040AssertManuscriptMarkers(t, w040ArchiveText(t, docx), "DOCX", test.keep, test.drop)
		})
	}
}

func writeW040ManuscriptFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func w040AssertManuscriptMarkers(t *testing.T, text, format string, keep, drop []string) {
	t.Helper()
	for _, marker := range keep {
		if !strings.Contains(text, marker) {
			t.Errorf("%s missing public marker %q", format, marker)
		}
	}
	for _, marker := range drop {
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
