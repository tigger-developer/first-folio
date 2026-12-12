//go:build folio_acceptance

// ABOUTME: Checks the generated contents and body in both editable and print targets.
// ABOUTME: Compares marked output with an unmarked edition of the same book.
package manuscript

import (
	"bytes"
	"encoding/xml"
	"io"
	"os/exec"
	"strings"
	"testing"
)

func notocVisible(t *testing.T, raw []byte) string {
	t.Helper()
	d := xml.NewDecoder(bytes.NewReader(raw))
	var b strings.Builder
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if c, ok := tok.(xml.CharData); ok {
			b.Write(c)
		}
	}
	return b.String()
}
func TestAT089Contents(t *testing.T) {
	bin := buildFontCLI(t)
	for _, format := range []string{"md", "org"} {
		for _, target := range []string{"docx", "odt", "pdf", "typ", "epub"} {
			t.Run(format+"-"+target, func(t *testing.T) {
				for _, marked := range []bool{false, true} {
					out := notocBook(t, bin, format, target, marked, false, true)
					var text string
					switch target {
					case "docx", "odt":
						key := "word/document.xml"
						if target == "odt" {
							key = "content.xml"
						}
						raw := logoMembers(t, out)[key]
						text = notocVisible(t, raw)
						if target == "docx" && (!bytes.Contains(raw, []byte("w:outlineLvl")) || !bytes.Contains(raw, []byte("folio-heading-1"))) {
							t.Error("body outline level or chapter anchor missing")
						}
						if target == "odt" && !bytes.Contains(raw, []byte("text:outline-level=")) {
							t.Error("ODT body heading levels missing")
						}
					case "epub":
						_, body, nav, ncx := inspectEpub(t, out)
						text = notocVisible(t, []byte("<book>"+stripEPUBDocuments(body)+"</book>"))
						for _, menu := range []string{nav, ncx} {
							if strings.Contains(menu, "Invitation") == marked {
								t.Error("wrong EPUB menu membership")
							}
						}
						if msg, err := exec.Command("epubcheck", "--failonwarnings", out).CombinedOutput(); err != nil {
							t.Fatal(err, string(msg))
						}
					default:
						if target == "typ" {
							pdf := out + ".pdf"
							if msg, err := exec.Command("typst", "compile", out, pdf).CombinedOutput(); err != nil {
								t.Fatal(err, string(msg))
							}
							out = pdf
						}
						raw, err := exec.Command("pdftotext", "-layout", out, "-").Output()
						if err != nil {
							t.Fatal(err)
						}
						text = string(raw)
						outline, err := exec.Command("pdftohtml", "-xml", "-stdout", out).Output()
						if err != nil {
							t.Fatal(err)
						}
						_, bookmark, _ := strings.Cut(string(outline), "<outline>")
						if !strings.Contains(strings.ToLower(bookmark), "invitation") {
							t.Error("PDF bookmark missing")
						}
					}
					text = strings.ToLower(text)
					wanted := 2
					if marked {
						wanted = 1
					}
					if strings.Count(text, "invitation") != wanted || strings.Count(text, "bonus") != wanted || strings.Count(text, "afterword") != 2 || strings.Count(text, "offerbodyprobe") != 1 {
						t.Errorf("marked=%t contents/body counts: invitation %d bonus %d afterword %d", marked, strings.Count(text, "invitation"), strings.Count(text, "bonus"), strings.Count(text, "afterword"))
					}
				}
			})
		}
	}
}

// EPUBCheck belongs to the opt-in acceptance toolchain.
func TestAT089EmptyMenu(t *testing.T) {
	bin := buildFontCLI(t)
	for _, format := range []string{"md", "org"} {
		out := notocBook(t, bin, format, "epub", true, true, true)
		if msg, err := exec.Command("epubcheck", "--failonwarnings", out).CombinedOutput(); err != nil {
			t.Fatal(err, string(msg))
		}
	}
}
func stripEPUBDocuments(s string) string {
	for _, tag := range []string{"<?xml", "<!DOCTYPE"} {
		for {
			start := strings.Index(s, tag)
			if start < 0 {
				break
			}
			end := strings.Index(s[start:], ">")
			s = s[:start] + s[start+end+1:]
		}
	}
	return s
}
