//go:build folio_acceptance

// ABOUTME: Checks actual front and body margins in fixed-page manuscript outputs.
// ABOUTME: Exercises the numbering boundary at an unnumbered first heading.
package manuscript

import (
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestAT098FrontMargin(t *testing.T) {
	bin := buildFontCLI(t)
	for _, ext := range []string{"pdf", "typ", "docx", "odt"} {
		t.Run(ext, func(t *testing.T) {
			dir := t.TempDir()
			input, out := filepath.Join(dir, "sample.md"), filepath.Join(dir, "sample."+ext)
			writeFile(t, input, "---\ntitle: Test\n---\nFrontsample\n\n# Foreword <!-- unnumbered --> <!-- layout: chapter -->\n\nBodysample\n")
			writeFile(t, filepath.Join(dir, "script.yaml"), "folio:\n  manuscript:\n    margin: 40pt\n    frontmatter: {margin: 60pt}\n    paragraph-indent: 0pt\n    title-page: {enabled: false}\n    toc: {enabled: false}\n    page-header: {enabled: false}\n    page-footer: {enabled: false}\n")
			if msg, err := epubConvert(t, bin, dir, input, out); err != nil {
				t.Fatal(err, msg)
			}
			switch ext {
			case "typ", "pdf":
				if ext == "typ" {
					commandOutput(t, exec.Command("typst", "compile", out, out+".pdf"))
					out += ".pdf"
				}
				extractFontPDF(t, out)
				xml := readFile(t, filepath.Join(dir, "output.xml"))
				for _, pair := range []string{"90:Frontsample", "60:Bodysample"} {
					parts := strings.Split(pair, ":")
					if !regexp.MustCompile(`left="` + parts[0] + `"[^\n]*` + parts[1]).MatchString(xml) {
						t.Errorf("want %s in %s", pair, xml)
					}
				}
			case "docx":
				requireCreditTokens(t, string(logoMembers(t, out)["word/document.xml"]), `w:left="1200" w:right="1200"`, `w:left="800" w:right="800"`)
			case "odt":
				requireCreditTokens(t, string(logoMembers(t, out)["styles.xml"]), `fo:margin-left="60pt" fo:margin-right="60pt"`, `fo:margin-left="40pt" fo:margin-right="40pt"`)
			}
		})
	}
}
