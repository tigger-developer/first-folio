//go:build folio_acceptance

// ABOUTME: Checks actual front and body margins in fixed-page manuscript outputs.
// ABOUTME: Checks generated sections, a standalone part and ordinary chapter prose.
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
			writeFile(t, input, "---\ntitle: Titlesample\n---\n# Partsample\n\n## Chaptersample\n\nBodysample\n\n# Afterword <!-- unnumbered --> <!-- layout: chapter -->\n\nEndsample\n")
			writeFile(t, filepath.Join(dir, "script.yaml"), `folio:
  manuscript:
    margin: 40pt
    paragraph-indent: 0pt
    title-page: {margin: 60pt, title-block-align: top-left}
    copyright: {margin: 70pt, enabled: true, credits: [Legalsample], align: left, blank-page-before: false}
    toc: {margin: 80pt, title: Contentsample}
    part: {margin: 90pt, align: left}
    page-header: {enabled: false}
    page-footer: {enabled: false}
`)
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
				if strings.Count(xml, `<page number=`) != 6 {
					t.Errorf("unexpected page count %d", strings.Count(xml, `<page number=`))
				}
				for _, pair := range []string{"90:Titlesample", "105:Legalsample", "120:Contentsample", "135:Partsample", "60:Bodysample", "60:Endsample"} {
					parts := strings.Split(pair, ":")
					if !regexp.MustCompile(`left="` + parts[0] + `"[^\n]*` + parts[1]).MatchString(xml) {
						t.Errorf("want %s in %s", pair, xml)
					}
				}
			case "docx":
				requireCreditTokens(t, string(logoMembers(t, out)["word/document.xml"]), `w:left="1400" w:right="1400"`, `w:left="1600" w:right="1600"`, `w:left="1800" w:right="1800"`, `w:left="1200" w:right="1200"`, `w:left="800" w:right="800"`)
			case "odt":
				requireCreditTokens(t, string(logoMembers(t, out)["styles.xml"]), `fo:margin-left="70pt" fo:margin-right="70pt"`, `fo:margin-left="80pt" fo:margin-right="80pt"`, `fo:margin-left="90pt" fo:margin-right="90pt"`, `fo:margin-left="60pt" fo:margin-right="60pt"`, `fo:margin-left="40pt" fo:margin-right="40pt"`)
			}
		})
	}
}
