//go:build folio_acceptance

// ABOUTME: Measures manuscript quote and block-code layout at the CLI boundary.
// ABOUTME: Uses the same inputs for direct PDF, compiled Typst and editable exports.
package app

import (
	"archive/zip"
	"fmt"
	"io"
	"math"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func blockMatrix(t *testing.T, run func(*testing.T, string, string)) {
	t.Helper()
	for _, src := range []string{"md", "org"} {
		for _, ext := range []string{"pdf", "typ", "docx", "odt"} {
			t.Run(src+"/"+ext, func(t *testing.T) { t.Setenv("HOME", t.TempDir()); run(t, src, ext) })
		}
	}
}

const blockBase = "folio:\n  mono: {font: {family: Iosevka Publish, size: 9pt}}\n  manuscript:\n    title-page: {enabled: false}\n    toc: {enabled: false}\n    font: {size: 12pt}\n    paragraph-spacing: 0pt\n    "

type blockResult struct {
	pdf string
	pkg map[string]*officeXML
}

// Static text has no fields to refresh. Batch each set in one private
// LibreOffice process so the comparisons share a font cache.
func blockProofs(t *testing.T, src, ext, body string, settings ...string) []blockResult {
	t.Helper()
	d := t.TempDir()
	input := proseSource(t, d, "book."+src, body)
	proofs := make([]blockResult, len(settings))
	var inputs []string
	for i, s := range settings {
		proseSource(t, d, "script.yaml", blockBase+s+"\n")
		stem := filepath.Join(d, fmt.Sprintf("book%d", i))
		dst := stem + "." + ext
		proofs[i].pdf = stem + ".pdf"
		if ext == "docx" || ext == "odt" {
			proofs[i].pkg = proseConvert(t, input, dst)
			inputs = append(inputs, dst)
			continue
		}
		if status, _, diag := runApp(t, "manuscript", input, dst); status != 0 {
			t.Fatal(diag)
		}
		if ext == "typ" {
			proseTool(t, "typst", "compile", dst, proofs[i].pdf)
		}
	}
	if len(inputs) > 0 {
		args := []string{"-env:UserInstallation=" + proseFileURL(filepath.Join(d, "profile")), "--headless", "--convert-to", "pdf", "--outdir", d}
		proseTool(t, "soffice", append(args, inputs...)...)
	}
	return proofs
}

func TestAT044_1QuoteGeometry(t *testing.T) {
	blockMatrix(t, func(t *testing.T, src, ext string) {
		quote := "> Gamma\n>\n> Theta"
		if src == "org" {
			quote = "#+begin_quote\nGamma\n\nTheta\n#+end_quote"
		}
		body := "Alpha\n\n" + quote + "\n\nDelta\n"
		if src == "org" {
			body += "\n#+begin_quote\nFirstAdjacent\n#+end_quote\n\n#+begin_quote\nNextAdjacent\n#+end_quote\n"
		} else {
			body += "\n> FirstAdjacent\n\n> NextAdjacent\n"
		}
		var adjacent float64
		var base [5]float64
		for i, proof := range blockProofs(t, src, ext, body,
			"quoted-block: {font: {size: 9pt}, indent: 0pt, space-before: 0pt, space-after: 0pt}",
			"quoted-block: {font: {size: 9pt}, indent: 1em, space-before: 3pt, space-after: 9pt}",
			"quoted-block: {font: {size: 9pt}}\n    quote-block-indent: 0pt\n    quoted-block-spacing: 0pt",
		) {
			path, pkg := proof.pdf, proof.pkg
			a, g, h, d := w073WordBounds(t, path, "Alpha"), w073WordBounds(t, path, "Gamma"), w073WordBounds(t, path, "Theta"), w073WordBounds(t, path, "Delta")
			got := [5]float64{g.xMin, h.xMin, g.yMin - a.yMin, h.yMin - g.yMin, d.yMin - h.yMin}
			if i == 0 {
				adjacent = w073WordBounds(t, path, "NextAdjacent").yMin - w073WordBounds(t, path, "FirstAdjacent").yMin
				base = got
				continue
			}
			if i == 2 && math.Abs(w073WordBounds(t, path, "NextAdjacent").yMin-w073WordBounds(t, path, "FirstAdjacent").yMin-adjacent) > 1 {
				t.Error("adjacent legacy and new geometry differ")
			}
			want := [5]float64{}
			if i == 1 {
				want = [5]float64{12, 12, 3, 0, 9}
			}
			for j, v := range got {
				if math.Abs(v-base[j]-want[j]) > 1 {
					t.Errorf("case %d metric %d: delta %.2f want %.2f", i, j, v-base[j], want[j])
				}
			}
			if pkg != nil && i == 1 {
				for _, marker := range []string{"Gamma", "Theta"} {
					p := officeParagraph(t, officeBody(t, pkg, ext), marker)
					officeAssertLength(t, officeEffective(t, pkg, ext, p), ext, "ind", "left", "paragraph-properties", "margin-left", 12)
				}
				for _, c := range []struct {
					m, s string
					want float64
				}{{"Gamma", "before", 3}, {"Theta", "after", 9}} {
					if v := proseParagraphSpace(t, pkg, ext, c.m, c.s); math.Abs(v-c.want) > 0.051 {
						t.Errorf("%s %s %.2f", c.m, c.s, v)
					}
				}
			}
		}
	})
}

func blockWidth(t *testing.T, path, word string) float64 {
	t.Helper()
	// Poppler may split a tracked word into several boxes. Measure the
	// complete marker on one baseline, including the gaps between glyphs.
	matches := wordREW073.FindAllStringSubmatch(proseTool(t, "pdftotext", "-bbox", path, "-"), -1)
	for i, first := range matches {
		text := ""
		for _, next := range matches[i:] {
			text += next[5]
			if next[2] != first[2] || !strings.HasPrefix(word, text) {
				break
			}
			if text == word {
				left, err := strconv.ParseFloat(first[1], 64)
				if err != nil {
					t.Fatal(err)
				}
				right, err := strconv.ParseFloat(next[3], 64)
				if err != nil {
					t.Fatal(err)
				}
				return right - left
			}
		}
	}
	t.Fatalf("cannot find %q on a single PDF line", word)
	return 0
}

func TestAT044_2CodeTypography(t *testing.T) {
	blockMatrix(t, func(t *testing.T, src, ext string) {
		body := "Inline `InlineToken` here\n\n> Quote `QuoteToken` here\n\n```\nBlockToken\n  Other\n```\n"
		if src == "org" {
			body = "Inline =InlineToken= here\n\n#+begin_quote\nQuote =QuoteToken= here\n#+end_quote\n\n#+begin_src text\nBlockToken\n  Other\n#+end_src\n"
		}
		override := "code-block: {font: {family: DejaVu Sans Mono, size: 12pt, weight: bold, style: italic, case: upper, stretch: %d%%, letter-spacing: %s}}"
		var widths [5]float64
		var inline, quoted float64
		for i, proof := range blockProofs(t, src, ext, body, "code-block: {}", "code-block: {font: {family: Iosevka Publish, size: 9pt}}", fmt.Sprintf(override, 100, "0pt"), fmt.Sprintf(override, 100, "0.1em"), fmt.Sprintf(override, 150, "0.1em")) {
			path, pkg := proof.pdf, proof.pkg
			a, b := blockWidth(t, path, "InlineToken"), blockWidth(t, path, "QuoteToken")
			if i == 0 {
				inline, quoted = a, b
			}
			if math.Abs(a-inline) > 0.3 || math.Abs(b-quoted) > 0.3 {
				t.Error("inline code changed")
			}
			marker := "BlockToken"
			if i >= 2 {
				marker = "BLOCKTOKEN"
			}
			widths[i] = blockWidth(t, path, marker)
			if i == 4 {
				fonts := proseTool(t, "pdffonts", path)
				if !strings.Contains(strings.ToLower(fonts), "dejavusansmono") {
					t.Errorf("font inventory %s", fonts)
				}
				if pkg != nil {
					if ext == "odt" {
						marker = "BlockToken"
					} // ODT retains source text and applies fo:text-transform.
					p := officeParagraph(t, officeBody(t, pkg, ext), marker)
					layers := officeEffective(t, pkg, ext, p)
					if ext == "docx" {
						for key, want := range map[string]string{"sz": "24", "w": "150", "spacing": "24", "b": "true", "i": "true"} {
							officeAssertEffective(t, layers, key, "val", want)
						}
						officeAssertEffective(t, layers, "rFonts", "ascii", "DejaVu Sans Mono")
					} else {
						for key, want := range map[string]string{"font-size": "12pt", "font-weight": "bold", "font-style": "italic", "letter-spacing": "1.2pt", "text-scale": "150%", "text-transform": "uppercase"} {
							officeAssertEffective(t, layers, "text-properties", key, want)
						}
					}
				}
			}
		}
		if ext == "odt" || ext == "docx" {
			t.Logf("LibreOffice block widths: %v", widths)
		}
		if math.Abs(widths[0]-widths[1]) > 0.3 || widths[3] <= widths[2] || math.Abs(widths[4]/widths[3]-1.5) > 0.075 {
			t.Errorf("block width sequence %v", widths)
		}
	})
}

func TestAT044_2LiteralFlow(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	body := "`Promoted`\n\n```\n" + strings.Repeat("Line  item\n", 110) + "FinalLine\n```\n"
	path := blockProofs(t, "md", "pdf", body, "code-block: {font: {case: upper}}")[0].pdf
	text := proseTool(t, "pdftotext", "-layout", path, "-")
	if len(regexp.MustCompile("LINE  +ITEM").FindAllString(text, -1)) != 110 || !strings.Contains(text, "FINALLINE") || !strings.Contains(text, "PROMOTED") {
		t.Errorf("lost literal text or case: %.145s", text)
	}
}

func TestAT044_2EPUBFlow(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	src := proseSource(t, dir, "book.md", "---\ntitle: Probe\nauthor: Author\n---\n# Part\n\n## Chapter\n\n```\nMixedCode\n```\n")
	var first string
	for i, settings := range []string{"code-block: {}", "code-block: {font: {case: upper, size: 24pt}}"} {
		proseSource(t, dir, "script.yaml", blockBase+settings+"\n")
		dst := filepath.Join(dir, "book.epub")
		if status, _, diag := runApp(t, "manuscript", src, dst); status != 0 {
			t.Fatal(diag)
		}
		z, err := zip.OpenReader(dst)
		if err != nil {
			t.Fatal(err)
		}
		var css string
		found := false
		for _, f := range z.File {
			if !strings.HasSuffix(f.Name, ".css") && !strings.HasSuffix(f.Name, ".xhtml") {
				continue
			}
			r, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			data, err := io.ReadAll(r)
			r.Close()
			if err != nil {
				t.Fatal(err)
			}
			if strings.HasSuffix(f.Name, ".css") {
				css += string(data)
			} else if strings.Contains(string(data), "MixedCode") {
				found = true
			}
		}
		z.Close()
		if !found || css == "" || i > 0 && css != first {
			t.Error("EPUB code or CSS changed")
		}
		first = css
	}
}

func TestAT044_2NonManuscript(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	proseSource(t, dir, "script.yaml", blockBase+"quote-block-indent: 7mm\n    quoted-block-spacing: 8pt\n    code-block: {font: {case: upper}}\n")
	play := proseSource(t, dir, "play.org", officeSources[".org"])
	letters := proseSource(t, dir, "letters.org", "#+AUTHOR: Author\n* Letters :letter:\n** Subject :subject:\nHello\n*** Recipient :to:\n**** Theatre :org:\n")
	for _, args := range [][]string{{"convert", play, filepath.Join(dir, "play.docx")}, {"letter", letters, "--format", "docx"}} {
		if status, _, diag := runApp(t, args...); status != 0 || strings.Contains(diag, "quote-block-indent") || strings.Contains(diag, "quoted-block-spacing") {
			t.Errorf("%s: %s", args[0], diag)
		}
	}
}
