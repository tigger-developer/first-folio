//go:build folio_acceptance

// ABOUTME: Measures chapter labels, wrapped titles and dot leaders in real PDFs.
// ABOUTME: Checks the direct PDF and exported Typst paths with the same manuscript.
package manuscript

import (
	"encoding/xml"
	"math"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAT099TOCDisplay(t *testing.T) {
	bin := buildFontCLI(t)
	for _, ext := range []string{"pdf", "typ"} {
		t.Run(ext, func(t *testing.T) {
			dir := t.TempDir()
			src, out := filepath.Join(dir, "book.md"), filepath.Join(dir, "book."+ext)
			writeFile(t, src, "# Journey\n\n## Chapter 9. Noise\n\n## Chapter 10. Asking You Not To Leave the Harbour Until the Last of the Boats Returns to the Shore\n\n## Chapter 11. Arrested\n\n## Afterword <!-- unnumbered -->\n")
			writeFile(t, filepath.Join(dir, "script.yaml"), `folio:
  manuscript:
    page: 5x8in
    title-page: {enabled: false}
    chapter: {show-number: true, show-name: true, explicit-numbering: source, separator: ". "}
    toc:
      font: {size: 10pt}
      leader: {size: 0.8em, spacing: 0.5em, color: "#888888"}
      chapter-number: {align: right, gap: 0.5em}
`)
			if msg, err := epubConvert(t, bin, dir, src, out); err != nil {
				t.Fatal(err, msg)
			}
			if ext == "typ" {
				commandOutput(t, exec.Command("typst", "compile", out, out+".pdf"))
				out += ".pdf"
			}
			html := commandOutput(t, exec.Command("pdftohtml", "-xml", "-stdout", "-f", "1", "-l", "1", out))
			requireCreditTokens(t, html, `color="#888888"`, `size="12"`, "Afterword", "href=")
			bounds := commandOutput(t, exec.Command("pdftotext", "-f", "1", "-l", "1", "-bbox", out, "-"))
			type word struct {
				Left  float64 `xml:"xMin,attr"`
				Right float64 `xml:"xMax,attr"`
				Top   float64 `xml:"yMin,attr"`
				Text  string  `xml:",chardata"`
			}
			var doc struct {
				Words []word `xml:"body>doc>page>word"`
			}
			if err := xml.Unmarshal([]byte(bounds), &doc); err != nil {
				t.Fatal(err)
			}
			words := map[string]word{}
			for _, w := range doc.Words {
				words[w.Text] = w
			}
			for _, key := range strings.Fields("9. 10. 11. Noise Asking Arrested Shore") {
				if words[key].Text == "" {
					t.Fatalf("missing %s: %v", key, doc.Words)
				}
			}
			for _, key := range []string{"10.", "11."} {
				if math.Abs(words["9."].Right-words[key].Right) > 0.3 {
					t.Errorf("number edge: %v %v", words["9."], words[key])
				}
			}
			for _, key := range []string{"Asking", "Arrested"} {
				if math.Abs(words["Noise"].Left-words[key].Left) > 0.3 {
					t.Errorf("title start: %v", words[key])
				}
			}
			if words["Shore"].Top <= words["Asking"].Top+4 {
				t.Fatal("fixture did not wrap")
			}
			for _, w := range doc.Words {
				if math.Abs(w.Top-words["Shore"].Top) < 0.2 {
					if math.Abs(w.Left-words["Noise"].Left) > 0.3 {
						t.Errorf("wrap: %v", w)
					}
					break
				}
			}
		})
	}
}

func TestAT099TOCSwitches(t *testing.T) {
	bin := buildFontCLI(t)
	dir := t.TempDir()
	input, out := filepath.Join(dir, "book.org"), filepath.Join(dir, "book.pdf")
	writeFile(t, input, "* Opening\n** Chapter 9. Short\n** Chapter 10. Longer\n")
	render := func(options string) string {
		t.Helper()
		writeFile(t, filepath.Join(dir, "script.yaml"), "folio:\n  manuscript:\n    title-page: {enabled: false}\n    chapter: {show-number: true, explicit-numbering: source, separator: '. '}\n    toc:\n      links: false\n      "+options+"\n")
		if msg, err := epubConvert(t, bin, dir, input, out); err != nil {
			t.Fatal(err, msg)
		}
		html := commandOutput(t, exec.Command("pdftohtml", "-xml", "-stdout", "-f", "1", "-l", "1", out))
		if strings.Contains(html, "href=") {
			t.Fatal("disabled links reappeared")
		}
		return commandOutput(t, exec.Command("pdftotext", "-layout", "-f", "1", "-l", "1", out, "-"))
	}
	dense := render("leader: {spacing: 0.1em}")
	sparse := render("leader: {spacing: 0.8em}")
	if strings.Count(dense, ".") <= strings.Count(sparse, ".") || strings.Count(sparse, ".") <= 2 {
		t.Fatalf("leader density: %q, %q", dense, sparse)
	}
	off := render("dot-leaders: false\n      chapter-number: {align: left}")
	if strings.Count(off, ".") != 2 {
		t.Errorf("leaders visible: %s", off)
	}
	var starts []int
	for _, line := range strings.Split(off, "\n") {
		if strings.Contains(line, "Short") || strings.Contains(line, "Longer") {
			starts = append(starts, len(line)-len(strings.TrimLeft(line, " ")))
		}
	}
	if len(starts) != 2 || starts[0] != starts[1] {
		t.Errorf("left-aligned numbers: %s", off)
	}
	hidden := render("page-numbers: false\n      chapter-number: {align: right}")
	if !strings.HasSuffix(strings.TrimSpace(hidden), "Longer") || strings.Count(hidden, ".") != 2 {
		t.Errorf("hidden page numbers: %s", hidden)
	}
}
