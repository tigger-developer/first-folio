// ABOUTME: Exercises contribution credits through the public manuscript command.
// ABOUTME: Checks count isolation, visibility and diagnostics before publication.
package manuscript

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func creditText(t *testing.T, path string) string {
	t.Helper()
	var text strings.Builder
	if strings.HasSuffix(path, ".pdf") {
		return commandOutput(t, exec.Command("pdftotext", "-layout", path, "-"))
	}
	d := xml.NewDecoder(bytes.NewReader(logoMembers(t, path)["word/document.xml"]))
	for {
		tok, err := d.Token()
		if err == io.EOF {
			return text.String()
		}
		if err != nil {
			t.Fatal(err)
		}
		switch v := tok.(type) {
		case xml.CharData:
			text.Write(v)
		case xml.EndElement:
			if v.Name.Local == "p" {
				text.WriteByte('\n')
			}
		}
	}
}

func TestRT095SignatureCounts(t *testing.T) {
	bin := buildFontCLI(t)
	for format, src := range map[string]string{
		"md":  "---\ntitle: Orchard\nauthor: Novelist\nattribution: by\nwordcount: auto\n---\n# Journey\n\nLast two words.\n\n::: signature\n**Guest**\n_Editor_\n:::\n\n::: signature\nWriter\n:::\n\nNext paragraph.\n\n```text\n::: signature\nExample\n:::\n```\n\n# Private <!-- noexport -->\n::: signature\nSecret\n",
		"org": "#+TITLE: Orchard\n#+AUTHOR: Novelist\n#+ATTRIBUTION: by\n#+WORDCOUNT: auto\n* Journey\n\nLast two words.\n\n#+BEGIN_SIGNATURE\n*Guest*\n/Editor/\n#+END_SIGNATURE\n\n#+begin_signature\nWriter\n#+end_signature\n\nNext paragraph.\n\n#+begin_src text\n#+BEGIN_SIGNATURE\nExample\n#+END_SIGNATURE\n#+end_src\n\n* Private :noexport:\n#+BEGIN_SIGNATURE\nSecret\n* Letter :letter:\n#+BEGIN_SIGNATURE\nSecret\n",
	} {
		for _, ext := range []string{"pdf", "docx"} {
			t.Run(format+ext, func(t *testing.T) {
				dir := t.TempDir()
				input, out := filepath.Join(dir, "book."+format), filepath.Join(dir, "book."+ext)
				before, _, _ := strings.Cut(src, "Last two words.")
				writeFile(t, input, before+"Last two words.\n")
				if msg, e := epubConvert(t, bin, dir, input, out); e != nil {
					t.Fatal(e, msg)
				}
				prefix := strings.Contains(strings.Join(strings.Fields(creditText(t, out)), " "), "by Novelist")
				if format == "md" && !prefix {
					t.Fatal("missing Markdown attribution in control")
				}
				for _, want := range []string{"5 words", "7 words", "LiteralCount"} {
					s := src
					if want == "7 words" {
						s = strings.Replace(s, "Next paragraph.", "Next paragraph.\n\nAnother Name", 1)
					}
					if want == "LiteralCount" {
						s = strings.Replace(s, "auto", want, 1)
					}
					writeFile(t, input, s)
					if msg, e := epubConvert(t, bin, dir, input, out); e != nil {
						t.Fatal(e, msg)
					}
					text := strings.Join(strings.Fields(creditText(t, out)), " ")
					opener := "::: signature"
					if format == "org" {
						opener = "#+BEGIN_SIGNATURE"
					}
					for _, word := range []string{want, "Guest", "Editor", "Writer", "Example", "Novelist", opener} {
						if strings.Count(text, word) != 1 {
							t.Errorf("want one %q in %q", word, text)
						}
					}
					if strings.Contains(text, "Secret") || strings.Contains(text, "by Novelist") != prefix {
						t.Errorf("metadata or privacy: %q", text)
					}
				}
			})
		}
	}
}

func TestRT095SignatureErrors(t *testing.T) {
	bin := buildFontCLI(t)
	for _, ext := range []string{"typ", "docx"} {
		t.Run(ext+"/control", func(t *testing.T) {
			dir := t.TempDir()
			input, out := filepath.Join(dir, "control.md"), filepath.Join(dir, "proof."+ext)
			writeFile(t, input, "::: note\nUnrelated\n:::\n\n```text\n::: signature\n***\n```\n\nPunctuation & text.\n")
			if msg, err := epubConvert(t, bin, dir, input, out); err != nil {
				t.Fatal(err, msg)
			}
			text := readFile(t, out)
			if ext == "docx" {
				text = creditText(t, out)
			}
			if !strings.Contains(text, "Unrelated") || !strings.Contains(text, "Punctuation") {
				t.Error("lost neighbouring text")
			}
		})
		for _, tc := range []struct{ name, body, key string }{
			{"empty", "::: signature\n \n:::", ":3"},
			{"nested", "::: signature\n::: signature\n:::\n:::", ":4"},
			{"unclosed", "::: signature\nHiddenCredit", ":3"},
			{"cross", "::: signature\nHiddenCredit", ":3"},
			{"raw", "::: signature\n`danger()`{=typst}\n:::", ":4"},
			{"image", "::: signature\n![alt](bad.png)\n:::", ":4"},
			{"note", "::: signature\nName[^1]\n:::", ":4"},
			{"list", "::: signature\n- One\n:::", ":4"},
			{"scene", "::: signature\n***\n:::", ":4"},
			{"heading", "::: signature\n# Heading\n:::", ":4"},
			{"link", "::: signature\n[Bad](javascript:alert)\n:::", ":4"},
			{"orphan", "#+END_SIGNATURE", ":3"},
			{"unknown", "typo: 2em", "typo"}, {"align", "align: bad", "align"}, {"negative", "space-after: -1mm", "space-after"},
			{"spacing", "space-before: bad", "space-before"}, {"font", "font: {size: 0pt}", "font.size"},
		} {
			t.Run(ext+"/"+tc.name, func(t *testing.T) {
				dir := t.TempDir()
				format := "md"
				if tc.name == "orphan" {
					format = "org"
				}
				input, out := filepath.Join(dir, "first."+format), filepath.Join(dir, "out."+ext)
				want := filepath.Base(input) + tc.key
				body := "Text\n\n" + tc.body + "\n"
				if !strings.HasPrefix(tc.key, ":") {
					writeFile(t, filepath.Join(dir, "script.yaml"), fmt.Sprintf("folio:\n  manuscript:\n    signature:\n      %s\n", tc.body))
					body = "Text\n"
					want = "folio.manuscript.signature." + tc.key
				}
				writeFile(t, input, body)
				args := []string{input}
				if tc.name == "cross" {
					next := filepath.Join(dir, "next.md")
					writeFile(t, next, ":::\n")
					args = append(args, next)
				}
				args = append(args, out)
				for _, dry := range []bool{false, true} {
					if dry {
						args[len(args)-1] = filepath.Join(dir, "fresh."+ext)
						args = append(args, "--dry-run")
					} else {
						writeFile(t, out, "unchanged")
					}
					msg, e := epubConvert(t, bin, dir, args...)
					if e == nil || !strings.Contains(msg, want) || strings.Contains(msg, "HiddenCredit") {
						t.Errorf("expected diagnostic %s, got %v %.240s", want, e, msg)
					}
					if dry {
						if _, err := os.Stat(filepath.Join(dir, "fresh."+ext)); !os.IsNotExist(err) {
							t.Error("dry run wrote output")
						}
					}
					if got := readFile(t, out); got != "unchanged" {
						t.Error("overwrote output")
					}
				}
			})
		}
	}
}
