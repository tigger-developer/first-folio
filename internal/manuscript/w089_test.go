// ABOUTME: Exercises manuscript contents exclusions through the published CLI.
// ABOUTME: Checks real EPUB spine content and both navigation documents.
package manuscript

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func notocBook(t *testing.T, bin, format, target string, marked, all, contents bool) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "script.yaml"), "folio:\n  manuscript:\n    toc:\n      enabled: "+map[bool]string{true: "true", false: "false"}[contents]+"\n      include-parts: true\n      include-chapters: true\n      include-sections: true\n")
	meta := "---\ntitle: Orchard\nidentifier: urn:example:orchard\n---\n"
	sig := "#"
	mark := " <!-- notoc -->"
	private := " <!-- noexport -->"
	if format == "org" {
		meta = "#+TITLE: Orchard\n#+IDENTIFIER: urn:example:orchard\n"
		sig = "*"
		mark = " :notoc:"
		private = " :noexport:"
	}
	heading := func(level int, name string, hide bool) string {
		if marked && (hide || all) {
			name += mark
		}
		return strings.Repeat(sig, level) + " " + name + "\n\n"
	}
	source := meta + heading(1, "Orchard", false) + heading(2, "Invitation", true) + "OfferBodyProbe.\n\n" + heading(3, "Bonus", false) + "NestedBodyProbe.\n\n" + heading(2, "Afterword", false) + "PublicBodyProbe.\n\n" + heading(2, "Private"+private, true) + "PrivateBodyProbe.\n"
	if target == "epub" && !all {
		literal := "\n\n```\n## Example <!-- notoc -->\n```\n\n"
		if format == "org" {
			literal = "\n\n#+BEGIN_SRC text\n** Example :notoc:\n#+END_SRC\n\n"
		}
		source = strings.Replace(source, "PublicBodyProbe.", "PublicBodyProbe."+literal, 1)
	}
	if target == "epub" && !all {
		link := "[Read offer](#folio-heading-1)"
		if format == "org" {
			link = "[[#folio-heading-1][Read offer]]"
		}
		source = strings.Replace(source, "PublicBodyProbe.", "PublicBodyProbe. "+link, 1)
	}
	src := filepath.Join(dir, "book."+format)
	out := filepath.Join(dir, "book."+target)
	writeFile(t, src, source)
	if msg, err := epubConvert(t, bin, dir, src, out); err != nil {
		t.Fatal(err, msg)
	}
	return out
}
func TestRT089Branch(t *testing.T) {
	bin := buildFontCLI(t)
	for _, format := range []string{"md", "org"} {
		for _, all := range []bool{false, true} {
			for _, toc := range []bool{false, true} {
				out := notocBook(t, bin, format, "epub", true, all, toc)
				_, body, nav, ncx := inspectEpub(t, out)
				if !all && !strings.Contains(body, "Example") {
					t.Error("literal heading example missing")
				}
				if !all && (!strings.Contains(body, "#folio-heading-1\">Read offer</a>") || !strings.Contains(body, "id=\"folio-heading-1\"")) {
					t.Error("body link or chapter destination missing")
				}
				for _, menu := range []string{nav, ncx} {
					if strings.Contains(menu, "Invitation") || strings.Contains(menu, "Bonus") || strings.Contains(menu, "Afterword") == all || (all && !strings.Contains(menu, "Start of text")) {
						t.Errorf("%s all=%t invalid navigation: %s", format, all, menu)
					}
				}
				if strings.Count(body, "OfferBodyProbe") != 1 || strings.Count(body, "NestedBodyProbe") != 1 || strings.Contains(body, "PrivateBodyProbe") || strings.Contains(body, "<!-- notoc -->") || strings.Contains(body, "id=\"folio-contents\"") != toc {
					t.Errorf("%s invalid body or contents page", format)
				}
				if all && toc {
					if msg, err := exec.Command("epubcheck", "--failonwarnings", out).CombinedOutput(); err != nil {
						t.Errorf("%v: %s", err, msg)
					}
				}
			}
		}
	}
}
