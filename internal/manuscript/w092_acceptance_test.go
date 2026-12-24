//go:build folio_acceptance

// ABOUTME: Checks visible heading labels and contents in published manuscript formats.
package manuscript

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAT092Unnumbered(t *testing.T) {
	bin := buildFontCLI(t)
	for _, format := range []string{"md", "org"} {
		dir := t.TempDir()
		input := filepath.Join(dir, "book."+format)
		writeFile(t, filepath.Join(dir, "script.yaml"), "folio:\n  manuscript:\n    toc: {enabled: true, include-parts: true, include-chapters: true}\n    part: {show-number: true, show-name: true, prefix: 'Part ', separator: '. ', number-format: I}\n    chapter: {show-number: true, show-name: true, prefix: 'Chapter ', separator: '. ', number-format: '1'}\n")
		src := "---\ntitle: Proof\n---\n# Foreword <!-- unnumbered --> <!-- layout: chapter -->\n\nOpening.\n\n# Main\n\n## Character\n\nIntro.\n\n## Interlude <!-- unnumbered -->\n\nMiddle.\n\n## Return\n\nLast.\n"
		if format == "org" {
			src = "#+TITLE: Proof\n* Foreword :unnumbered:chapterlayout:\n\nOpening.\n\n* Main\n** Character\n\nIntro.\n\n** Interlude :unnumbered:\n\nMiddle.\n\n** Return\n\nLast.\n"
		}
		writeFile(t, input, src)
		for _, ext := range []string{"pdf", "typ", "docx", "odt", "epub"} {
			t.Run(format+"/"+ext, func(t *testing.T) {
				out := filepath.Join(dir, "book."+ext)
				if msg, e := epubConvert(t, bin, dir, input, out); e != nil {
					t.Fatal(e, msg)
				}
				var text string
				switch ext {
				case "epub":
					_, body, nav, ncx := inspectEpub(t, out)
					text = notocVisible(t, []byte("<book>"+stripEPUBDocuments(body)+"</book>"))
					for _, menu := range []string{nav, ncx} {
						if !strings.Contains(menu, "Foreword") || !strings.Contains(menu, "Interlude") {
							t.Error("missing unnumbered navigation entry")
						}
					}
				case "docx", "odt":
					member := "content.xml"
					if ext == "docx" {
						member = "word/document.xml"
					}
					text = notocVisible(t, logoMembers(t, out)[member])
				default:
					if ext == "typ" {
						pdf := out + ".pdf"
						if data, e := exec.Command("typst", "compile", out, pdf).CombinedOutput(); e != nil {
							t.Fatal(e, string(data))
						}
						out = pdf
					}
					data, e := exec.Command("pdftotext", "-layout", out, "-").Output()
					if e != nil {
						t.Fatal(e)
					}
					text = string(data)
				}
				if strings.Contains(strings.ToLower(text), "layout") {
					t.Errorf("directive leaked into %s", ext)
				}
				text = strings.ToLower(strings.Join(strings.Fields(text), " "))
				for _, want := range []string{"foreword", "part i. main", "chapter 1. character", "interlude", "chapter 2. return"} {
					if strings.Count(text, want) < 2 {
						t.Errorf("%q missing from body or contents: %s", want, text)
					}
				}
				for _, bad := range []string{". foreword", ". interlude", "foliounlistedheading", "<!-- unnumbered -->", ":unnumbered:"} {
					if strings.Contains(text, bad) {
						t.Errorf("unexpected %q", bad)
					}
				}
			})
		}
	}
}

func TestAT092ChapterLayout(t *testing.T) {
	bin := buildFontCLI(t)
	for format, src := range map[string]string{
		"md":  "---\ntitle: Proof\n---\n# Foreword <!-- unnumbered --> <!-- layout: chapter -->\n\nOpening prose.\n\n# Main\n\nDivider prose.\n\n# Afterword <!-- layout: chapter --> <!-- unnumbered -->\n\nClosing prose.\n",
		"org": "#+TITLE: Proof\n* Foreword :unnumbered:chapterlayout:\n\nOpening prose.\n\n* Main\n\nDivider prose.\n\n* Afterword :chapterlayout:unnumbered:\n\nClosing prose.\n",
	} {
		dir := t.TempDir()
		input := filepath.Join(dir, "book."+format)
		writeFile(t, input, src)
		writeFile(t, filepath.Join(dir, "script.yaml"), "folio:\n  manuscript:\n    part: {blank-page-after: true, show-name: true}\n    chapter: {blank-page-after: false, page-break-before: true}\n")
		out := filepath.Join(dir, "book.pdf")
		if msg, err := epubConvert(t, bin, dir, input, out); err != nil {
			t.Fatal(err, msg)
		}
		data, err := exec.Command("pdftotext", "-layout", out, "-").Output()
		if err != nil {
			t.Fatal(err)
		}
		pages := strings.Split(strings.ToLower(string(data)), "\f")
		for title, prose := range map[string]string{"foreword": "opening prose", "afterword": "closing prose", "main": "divider prose"} {
			found := false
			for _, page := range pages {
				if strings.Contains(page, prose) {
					found = true
					if strings.Contains(page, title) != (title != "main") {
						t.Errorf("%s %s: %q", format, title, page)
					}
				}
			}
			if !found {
				t.Errorf("%s missing %s: %q", format, prose, pages)
			}
		}
	}
}
