//go:build folio_acceptance

// ABOUTME: Measures chapter label insets relative to the part heading.
// ABOUTME: Verifies independent TOC edges and body fallback in the compiled PDF.
package manuscript

import (
	"math"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
)

func TestAT100ContentsInset(t *testing.T) {
	bin := buildFontCLI(t)
	dir := t.TempDir()
	input, out := filepath.Join(dir, "book.md"), filepath.Join(dir, "book.pdf")
	writeFile(t, input, "# Crossing\n\n## Chapter 9. Noise\n\n## Chapter 10. Asking\n\nBodyproof\n")
	for _, inset := range []int{0, 14} {
		writeFile(t, filepath.Join(dir, "script.yaml"), "folio:\n  margin-left: 35pt\n  manuscript:\n    title-page: {enabled: false}\n    chapter: {show-number: true, explicit-numbering: source, separator: '. '}\n    toc:\n      margin: 65pt\n      margin-left: 50pt\n      margin-bottom: 22pt\n      chapter-number: {align: right, indent: "+strconv.Itoa(inset)+"pt, gap: 7pt}\n")
		if msg, err := epubConvert(t, bin, dir, input, out); err != nil {
			t.Fatal(err, msg)
		}
		xml := commandOutput(t, exec.Command("pdftotext", "-bbox", out, "-"))
		left := func(word string) float64 {
			m := regexp.MustCompile(`<word xMin="([0-9.]+)"[^>]*>` + regexp.QuoteMeta(word) + `</word>`).FindStringSubmatch(xml)
			if m == nil {
				t.Fatal(word)
			}
			v, _ := strconv.ParseFloat(m[1], 64)
			return v
		}
		if math.Abs(left("Crossing")-50) > 0.5 || math.Abs(left("10.")-left("Crossing")-float64(inset)) > 0.5 || math.Abs(left("Asking")-left("Noise")) > 0.5 || math.Abs(left("Bodyproof")-35) > 0.5 {
			t.Errorf("inset %d: part %g label %g titles %g %g body %g", inset, left("Crossing"), left("10."), left("Asking"), left("Noise"), left("Bodyproof"))
		}
	}
}

func TestAT100TOCBottom(t *testing.T) {
	bin := buildFontCLI(t)
	dir := t.TempDir()
	input, out := filepath.Join(dir, "book.md"), filepath.Join(dir, "book.pdf")
	src := "# Part\n"
	for i := 1; i < 45; i++ {
		src += "## Entry" + strconv.Itoa(i) + "\n"
	}
	writeFile(t, input, src)
	count := func(bottom string) int {
		writeFile(t, filepath.Join(dir, "script.yaml"), "folio:\n  manuscript:\n    page: 5x8in\n    title-page: {enabled: false}\n    toc:\n      margin: 20mm\n      margin-bottom: "+bottom+"\n")
		if msg, err := epubConvert(t, bin, dir, input, out); err != nil {
			t.Fatal(err, msg)
		}
		return len(regexp.MustCompile("Entry[0-9]+").FindAllString(commandOutput(t, exec.Command("pdftotext", "-f", "1", "-l", "1", out, "-")), -1))
	}
	if count("12mm") <= count("30mm") {
		t.Error("reducing bottom margin did not free space")
	}
}
