//go:build folio_acceptance

// ABOUTME: Exercises credit ownership and publication through the manuscript CLI.
// ABOUTME: Checks real PDF text, Office controls, EPUB links and contributor typography.
package manuscript

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const bylineSettings = `folio:
  manuscript:
    page: 5x8in
    title-page: {enabled: false}
    part: {name-case: upper}
    chapter: {show-number: true, show-name: true, separator: ". "}
    toc:
      font: {family: XCharter, size: 10pt}
      chapter-number: {align: right, gap: 0.5em}
      attribution: `

func bylineBook(format string) string {
	if format == "org" {
		return `#+TITLE: Collected
#+AUTHOR: Writer
* Foreword :unnumbered:chapterlayout:

Opening.

#+BEGIN_SIGNATURE
*Heloisa Prieto*
EditorTag
#+END_SIGNATURE

* Main
** Story

First.

#+BEGIN_SIGNATURE
[[https://example.org][Áine & Lee]]
#+END_SIGNATURE

** Story

Unsigned.

** Another

Text.

#+BEGIN_SIGNATURE
Mary Catherine Alexandra Harriet Frances Georgina Jones
#+END_SIGNATURE

** Hidden :notoc:

#+BEGIN_SIGNATURE
HiddenName
#+END_SIGNATURE

* Afterword :unnumbered:chapterlayout:

Ending.

#+BEGIN_SIGNATURE
Joe Bell
#+END_SIGNATURE
`
	}
	return `---
title: Collected
author: Writer
---
# Foreword <!-- unnumbered --> <!-- layout: chapter -->

Opening.

::: signature
**Heloisa Prieto**
EditorTag
:::

# Main
## Story

First.

::: signature
[Áine & Lee](https://example.org)
:::

## Story

Unsigned.

## Another

Text.

::: signature
Mary Catherine Alexandra Harriet Frances Georgina Jones
:::

## Hidden <!-- notoc -->

::: signature
HiddenName
:::

# Afterword <!-- unnumbered --> <!-- layout: chapter -->

Ending.

::: signature
Joe Bell
:::
`
}

func bylineExport(t *testing.T, bin, format, target, settings string, books ...string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "script.yaml"), bylineSettings+settings+"\n")
	var args []string
	for i, book := range books {
		src := filepath.Join(dir, fmt.Sprintf("book%d.%s", i, format))
		writeFile(t, src, book)
		args = append(args, src)
	}
	out := filepath.Join(dir, "book."+target)
	msg, err := epubConvert(t, bin, dir, append(args, out)...)
	if err != nil {
		t.Fatal(err, msg)
	}
	return out, msg
}

func TestRT105Settings(t *testing.T) {
	bin := buildFontCLI(t)
	dir := t.TempDir()
	src, out := filepath.Join(dir, "test.md"), filepath.Join(dir, "test.typ")
	writeFile(t, src, bylineBook("md"))
	writeFile(t, out, "sentinel")
	for _, bad := range []string{"false", "{bogus: true}", "{parts: 'false'}", "{prefix: 5}", `{prefix: "a\nb"}`, "{font: {size: -1em}}", "{font: {unknown: true}}", "{prefix: null}"} {
		writeFile(t, filepath.Join(dir, "script.yaml"), bylineSettings+bad+"\n")
		msg, err := epubConvert(t, bin, dir, src, out)
		if err == nil || !strings.Contains(msg, "folio.manuscript.toc.attribution") || readFile(t, out) != "sentinel" {
			t.Errorf("%s: %v %s", bad, err, msg)
			writeFile(t, out, "sentinel")
		}
	}
	global := filepath.Join(dir, "isolated-home", ".config", "first-folio")
	if err := os.MkdirAll(global, 0700); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(global, "script.yaml"), bylineSettings+"{enabled: true, prefix: signed}\n")
	writeFile(t, filepath.Join(dir, "script.yaml"), bylineSettings+"{parts: false, font: {size: 1em}}\n")
	writeFile(t, src, strings.Replace(bylineBook("md"), "title: Collected", "title: Collected\nfolio: {manuscript: {toc: {attribution: {prefix: ''}}}}", 1))
	for _, style := range []string{"british", "us"} {
		dst := filepath.Join(dir, style+".epub")
		if msg, err := epubConvert(t, bin, dir, src, dst, "--style", style); err != nil {
			t.Fatal(msg)
		}
		_, _, nav, _ := inspectEpub(t, dst)
		if !strings.Contains(nav, "Story Áine") || strings.Contains(nav, "Heloisa") || strings.Contains(nav, "signed Áine") {
			t.Error(nav)
		}
	}
	for _, ext := range []string{"docx", "odt"} {
		var control string
		for _, enabled := range []string{"false", "true"} {
			file, msg := bylineExport(t, bin, "md", ext, "{enabled: "+enabled+"}", bylineBook("md"))
			key := map[string]string{"docx": "word/document.xml", "odt": "content.xml"}[ext]
			visible := notocVisible(t, logoMembers(t, file)[key])
			if enabled == "false" {
				control = visible
			}
			if visible != control || !strings.Contains(visible, "Heloisa") || strings.Contains(msg, "multiple signatures") {
				t.Error(ext, msg)
			}
		}
	}
}

func TestRT105Ownership(t *testing.T) {
	bin := buildFontCLI(t)
	for _, format := range []string{"md", "org"} {
		h := "#"
		sig := "::: signature\n%s\n:::\n\n"
		excluded := " <!-- noexport -->"
		if format == "org" {
			h = "*"
			sig = "#+BEGIN_SIGNATURE\n%s\n#+END_SIGNATURE\n\n"
			excluded = " :noexport:"
		}
		sign := func(name string) string { return fmt.Sprintf(sig, name) }
		first := sign("Orphan") + h + " Volume\n\n" + h + h + " Ambiguous\n\n" + sign("One") + sign("Two") + h + h + " Alone\n\n" + h + h + h + " Subhead\n\n" + sign("Nested") + h + h + " Last\n\nProse.\n\n"
		if format == "org" {
			first = "#+TITLE: Proof\n" + first
		} else {
			first = "---\ntitle: Proof\n---\n" + first
		}
		second := sign("Sole") + h + " Private" + excluded + "\n\n" + sign("PrivateName")
		for _, ext := range []string{"pdf", "epub"} {
			for _, enabled := range []bool{false, true} {
				out, msg := bylineExport(t, bin, format, ext, fmt.Sprintf("{enabled: true, chapters: %t, prefix: via}", enabled), first, second)
				var toc string
				if ext == "pdf" {
					toc = commandOutput(t, exec.Command("pdftotext", "-f", "1", "-l", "1", out, "-"))
				} else {
					_, _, toc, _ = inspectEpub(t, out)
				}
				count := 0
				if enabled {
					count = 1
				}
				if strings.Count(toc, "via ") != count || strings.Contains(toc, "via Sole") != enabled || strings.Count(msg, "multiple signatures") != count || enabled && !strings.Contains(msg, "Ambiguous") {
					t.Errorf("%s %s: %s %s", format, ext, msg, toc)
				}
			}
		}
	}
}

func TestAT105Print(t *testing.T) {
	bin := buildFontCLI(t)
	for _, format := range []string{"md", "org"} {
		for _, ext := range []string{"pdf", "typ"} {
			t.Run(format+ext, func(t *testing.T) {
				for _, special := range []bool{false, true} {
					settings := "{enabled: true}"
					if special {
						settings = "{enabled: true, prefix: signed, font: {weight: bold, size: 1em}}\n      links: false\n      dot-leaders: false\n      page-numbers: false"
					}
					out, msg := bylineExport(t, bin, format, ext, settings, bylineBook(format))
					if strings.Contains(msg, "multiple signatures") {
						t.Error(msg)
					}
					if ext == "typ" {
						commandOutput(t, exec.Command("typst", "compile", out, out+".pdf"))
						out += ".pdf"
					}
					pages := strings.Split(creditText(t, out), "\f")
					contents := strings.Join(strings.Fields(pages[0]), " ")
					prefix := "by "
					if special {
						prefix = "signed "
					}
					for _, name := range []string{"Heloisa Prieto", "Áine & Lee", "Mary Catherine Alexandra Harriet Frances Georgina Jones", "Joe Bell"} {
						if strings.Count(contents, prefix+name) != 1 {
							t.Errorf("%s missing or repeated: %s", name, contents)
						}
					}
					if !strings.Contains(contents, "FOREWORD "+prefix+"Heloisa") || strings.Contains(contents, "EditorTag") || strings.Contains(contents, "Hidden") || strings.Count(contents, prefix) != 4 || strings.Contains(strings.Join(pages[1:], ""), prefix+"Heloisa") {
						t.Errorf("leak: %s", contents)
					}
					html := commandOutput(t, exec.Command("pdftohtml", "-xml", "-stdout", "-f", "1", "-l", "1", out))
					if !special {
						for name, page := range map[string]int{"Heloisa": 2, "Áine": 4, "Jones": 6, "Bell": 8} {
							re := regexp.MustCompile(fmt.Sprintf(`href="[^"]*#%d">[^\n]*?%s`, page, name))
							if !re.MatchString(html) || len(pages) < page || !strings.Contains(pages[page-1], name) {
								t.Errorf("missing destination %s page %d", name, page)
							}
						}
						if !regexp.MustCompile(`FOREWORD .*? 1 MAIN .*? 2 .*? 3 .*? 4 .*? 5 AFTERWORD .*? 7$`).MatchString(contents) {
							t.Errorf("unexpected folios %q", contents)
						}
					}
					if strings.Contains(html, "href=") == special {
						t.Errorf("link policy %s", html)
					}
					entry := findFontEntry(t, extractFontPDF(t, out), "Heloisa")
					if entry.Bold != special || !special && (entry.Size < 13 || entry.Size > 14 || !strings.Contains(entry.Text, "<i>")) || special && entry.Size != 15 {
						t.Errorf("wrong font %+v", entry)
					}
				}
			})
		}
	}
}

func TestAT105EPUB(t *testing.T) {
	bin := buildFontCLI(t)
	for _, format := range []string{"md", "org"} {
		for _, visible := range []bool{true, false} {
			settings := "{enabled: true}"
			book := bylineBook(format)
			if !visible {
				settings = "{enabled: true}\n      enabled: false"
			}

			out, _ := bylineExport(t, bin, format, "epub", settings, book)
			op, body, nav, ncx := inspectEpub(t, out)
			for _, doc := range []string{nav, ncx} {
				if !strings.Contains(doc, "#folio-heading-4") || !strings.Contains(doc, "#folio-heading-7") {
					t.Errorf("missing repeated heading targets: %s", doc)
				}
			}
			if !regexp.MustCompile(`#folio-heading-4">1[.] Story by Áine`).MatchString(nav) || !regexp.MustCompile(`(?s)1[.] Story by Áine[^<]*</text>\s*</navLabel>\s*<content src="[^"]*#folio-heading-4"`).MatchString(ncx) {
				t.Error("wrong signed chapter target")
			}
			if op.Creator != "Writer" {
				t.Error(op.Creator)
			}
			for _, document := range []string{nav, ncx} {
				text := strings.Join(strings.Fields(notocVisible(t, []byte(document))), " ")
				if !strings.Contains(text, "1. Story by Áine") || strings.Contains(text, "2. Story by") || strings.Count(text, "by Heloisa Prieto") != 1 || strings.Count(text, "by Áine & Lee") != 1 || strings.Count(text, "by Joe Bell") != 1 || strings.Contains(text, "HiddenName") || strings.Contains(text, "EditorTag") {
					t.Errorf("navigation: %s", text)
				}
			}
			expected := 0
			if visible {
				expected = 4
			}
			if strings.Count(body, `class="folio-toc-attribution"`) != expected || strings.Count(body, "Heloisa") != 1+expected/4 || strings.Count(body, "EditorTag") != 1 {
				t.Errorf("wrong visible credits %s %t", format, visible)
			}
			if visible {
				var css string
				for name, b := range logoMembers(t, out) {
					if strings.HasSuffix(name, ".css") {
						css += string(b)
					}
				}
				requireCreditTokens(t, css, ".folio-toc-attribution", "font-style: italic", "FolioFace")
			}
		}
	}
}

func TestAT105NavigationFailure(t *testing.T) {
	for _, xml := range []string{
		`<nav type="toc"><a href="other.xhtml#h">Wrong file</a></nav>`,
		`<nav type="toc"><a href="book.xhtml#h">A</a><a href="book.xhtml#h">B</a></nav>`,
		`<nav type="landmarks"><a href="book.xhtml#h">Wrong nav</a></nav>`,
	} {
		if _, err := attributeNavigation([]byte(xml), "EPUB/nav.xhtml", map[string]string{"EPUB/book.xhtml#h": "by Jane"}); err == nil {
			t.Errorf("accepted inconsistent target: %s", xml)
		}
	}
}

func TestRT105Disabled(t *testing.T) {
	bin := buildFontCLI(t)
	for _, format := range []string{"md", "org"} {
		book := bylineBook(format)
		out, _ := bylineExport(t, bin, format, "epub", "{enabled: false}", book)
		_, body, nav, ncx := inspectEpub(t, out)
		if strings.Contains(nav+ncx, "Heloisa") || strings.Contains(body, "folio-toc-attribution") {
			t.Error("disabled attribution leaked")
		}
	}
}

func TestRT105Count(t *testing.T) {
	bin := buildFontCLI(t)
	dir := t.TempDir()
	input := filepath.Join(dir, "book.md")
	writeFile(t, input, strings.Replace(bylineBook("md"), "title: Collected", "title: Collected\nwordcount: auto", 1))
	var baseline string
	for _, enabled := range []bool{false, true} {
		writeFile(t, filepath.Join(dir, "script.yaml"), strings.Replace(bylineSettings, "title-page: {enabled: false}", "title-page: {enabled: true, include-wordcount: true}", 1)+fmt.Sprintf("{enabled: %t}\n", enabled))
		dst := filepath.Join(dir, fmt.Sprintf("book%t.pdf", enabled))
		if msg, err := epubConvert(t, bin, dir, input, dst); err != nil {
			t.Fatal(msg)
		}
		text := creditText(t, dst)
		count := regexp.MustCompile(`[0-9,]+ words`).FindString(text)
		if !enabled {
			baseline = count
		}
		if count == "" || count != baseline {
			t.Fatalf("count %q baseline %q", count, baseline)
		}
	}
}

func TestRT105OrdinaryLayout(t *testing.T) {
	dir := t.TempDir()
	src, out := filepath.Join(dir, "book.md"), filepath.Join(dir, "book.pdf")
	writeFile(t, src, bylineBook("md"))
	writeFile(t, filepath.Join(dir, "script.yaml"), `folio:
  manuscript:
    title-page: {enabled: false}
    toc:
      attribution: {enabled: true, prefix: 'per #["&"]'}
`)
	msg, err := epubConvert(t, buildFontCLI(t), dir, src, out)
	if err != nil {
		t.Fatal(err, msg)
	}
	toc := strings.Join(strings.Fields(strings.Split(creditText(t, out), "\f")[0]), " ")
	if strings.Count(toc, `per #["&"]`) != 4 || !strings.Contains(toc, `per #["&"] Heloisa Prieto`) {
		t.Fatal(toc)
	}
}
