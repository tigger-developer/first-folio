//go:build folio_acceptance

// ABOUTME: Verify signature layout and content in actual manuscript exports.
// ABOUTME: Measure pagination in PDF and inspect editable and reflowable keeps.
package manuscript

import (
	"encoding/xml"
	"fmt"
	"math"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func creditBook(format, variant string) string {
	extra := ""
	if variant == "override" {
		extra = "folio:\n  manuscript:\n    signature: {align: left}\n"
	}
	if format == "org" {
		return "#+TITLE: Proof\n#+AUTHOR: Novelist\n* Journey\n** Chapter One\n\nClosing\n\n#+BEGIN_SIGNATURE\n*Guestmark*\n/Credential/\nEditor & reader [[https://example.org][Site]] =Codeword= +Deleted+\n" + strings.Repeat("long description ", 10) + "\n#+END_SIGNATURE\n\nFollowing\n\n#+BEGIN_SIGNATURE\nSecondmark\n#+END_SIGNATURE\n\nFinaltext\n"
	}
	return "---\ntitle: Proof\nauthor: Novelist\n" + extra + "---\n# Journey\n\n## Chapter One\n\nClosing\n\n::: signature\n**Guestmark**  \n_Credential_\nEditor & reader [Site](https://example.org) `Codeword` ~~Deleted~~\n" + strings.Repeat("long description ", 10) + "\n:::\n\nFollowing\n\n::: signature\nSecondmark\n:::\n\nFinaltext\n"
}

func TestAT095SignatureExports(t *testing.T) {
	bin := buildFontCLI(t)
	for _, format := range []string{"md", "org"} {
		for _, variant := range []string{"default", "override", "case"} {
			for _, ext := range []string{"pdf", "typ", "docx", "odt", "epub"} {
				t.Run(format+"/"+variant+"/"+ext, func(t *testing.T) {
					dir := t.TempDir()
					input, out := filepath.Join(dir, "book."+format), filepath.Join(dir, "result."+ext)
					writeFile(t, input, creditBook(format, variant))
					cfg := "folio:\n  manuscript:\n    font: {size: 12pt}\n    chapter: {position: top}\n"
					align := "right"
					if variant == "override" {
						cfg += "    signature: {align: center, space-after: 2mm, font: {size: 0.9em}}\n"
						align = "center"
						if format == "md" {
							align = "left"
						}
					}
					if variant == "case" {
						cfg += "    signature: {font: {case: upper, weight: bold}}\n"
					}
					writeFile(t, filepath.Join(dir, "script.yaml"), cfg)
					if ext == "docx" {
						cmd := exec.Command(bin, "manuscript", input, out)
						cmd.Env = []string{"HOME=" + dir, "TMPDIR=" + dir}
						if b, err := cmd.CombinedOutput(); err != nil {
							t.Fatal(err, string(b))
						}
					} else if msg, err := epubConvert(t, bin, dir, input, out); err != nil {
						t.Fatal(err, msg)
					}
					if ext == "typ" {
						commandOutput(t, exec.Command("typst", "compile", out, out+".pdf"))
						out += ".pdf"
					}
					if strings.HasSuffix(out, ".pdf") {
						checkCreditPDF(t, out, align, variant)
					} else {
						checkCreditPackage(t, out, ext, align, variant)
					}
				})
			}
		}
	}
}

func checkCreditPDF(t *testing.T, path, align, variant string) {
	words := inlinePDFWords(t, path)
	key := "Guestmark"
	second := "Credential"
	if variant == "case" {
		key = "GUESTMARK"
		second = "CREDENTIAL"
	}
	a, b := words[key], words[second]
	if a.Text == "" || b.Text == "" || b.YMin <= a.YMin || words["Finaltext"].Text == "" || words["Following"].Text == "" {
		t.Fatalf("missing credit lines or following body: %q", creditText(t, path))
	}
	edge := func(w inlinePDFWord) float64 {
		switch align {
		case "center":
			return (w.XMin + w.XMax) / 2
		case "left":
			return w.XMin
		}
		return w.XMax
	}
	if math.Abs(edge(a)-edge(b)) > 2 || math.Abs(edge(a)-map[string]float64{"right": 538.6, "center": 297.64, "left": 56.7}[align]) > 3 {
		t.Errorf("%s edges: %+v %+v", align, a, b)
	}
	if a.YMin-words["Closing"].YMin < 20 {
		t.Error("missing before space")
	}
	entries := extractFontPDF(t, path)
	guest := findFontEntry(t, entries, key)
	size := 18
	if variant == "override" {
		size = 16
	}
	if !guest.Bold || guest.Size != size {
		t.Errorf("signature font %+v", guest)
	}
	if !strings.Contains(creditText(t, path), "Editor &") && variant != "case" {
		t.Error("missing punctuation")
	}
}

func checkCreditPackage(t *testing.T, out, ext, align, variant string) {
	files := logoMembers(t, out)
	var visible, raw, styles string
	switch ext {
	case "epub":
		_, body, nav, ncx := inspectEpub(t, out)
		raw = body
		if strings.Contains(nav+ncx, "Guestmark") || strings.Count(body, "folio-signature") != 2 {
			t.Error("signature count or navigation")
		}
		for name, b := range files {
			if strings.HasSuffix(name, ".css") {
				styles += string(b)
			}
		}
		visible = notocVisible(t, []byte("<book>"+stripEPUBDocuments(body)+"</book>"))
		requireCreditTokens(t, raw, "<strong", "<em", "<br", "https://example.org", "<code", "<del")
		requireCreditTokens(t, strings.ReplaceAll(styles, " ", ""), ".folio-signature", "text-align:"+align, "break-inside:avoid", "break-after:avoid", "text-indent:0")
		if variant == "override" {
			requireCreditTokens(t, styles, "0.9em")
		}
		if variant == "case" {
			requireCreditTokens(t, styles, "uppercase", "bold")
		}
	case "docx":
		raw = string(files["word/document.xml"])
		visible = creditText(t, out)
		styles = creditStyle(t, files["word/styles.xml"], "FolioSignature")
		requireCreditTokens(t, raw, "FolioSignature", "<w:br", "<w:b", "<w:i", "<w:strike")
		requireCreditTokens(t, string(files["word/_rels/document.xml.rels"]), "https://example.org")
		requireCreditTokens(t, styles, "keepLines", `firstLine="0"`, `val="`+align+`"`)
		if variant == "override" {
			requireCreditTokens(t, styles, `after="113"`, `val="22"`)
		} else {
			requireCreditTokens(t, styles, `before="360"`)
		}
	case "odt":
		raw = string(files["content.xml"])
		visible = notocVisible(t, files["content.xml"])
		styles = creditStyle(t, files["styles.xml"], "FolioSignature")
		requireCreditTokens(t, raw, `text:style-name="FolioSignatureStrong"`, `text:style-name="FolioSignatureEmphasis"`)
		requireCreditTokens(t, creditStyle(t, files["styles.xml"], "FolioSignatureStrong"), `font-weight="bold"`)
		requireCreditTokens(t, creditStyle(t, files["styles.xml"], "FolioSignatureEmphasis"), `font-style="italic"`)
		requireCreditTokens(t, raw, "FolioSignature", "line-break", "https://example.org")
		if align == "left" {
			align = "start"
		}
		requireCreditTokens(t, styles, "keep-together", `text-indent="0pt"`, `text-align="`+align+`"`)
		if variant == "override" {
			requireCreditTokens(t, styles, `font-size="10.8pt"`)
		} else {
			requireCreditTokens(t, styles, `margin-top="18pt"`)
		}
	}
	if strings.Contains(visible, ":::") || strings.Contains(visible, "BEGIN_SIGNATURE") {
		t.Error("delimiter leaked")
	}
	requireCreditTokens(t, strings.ToLower(visible), "guestmark", "credential", "editor & reader", "codeword", "deleted", "secondmark")
	requireCreditTokens(t, visible, "Finaltext", "Following")
}

func creditStyle(t *testing.T, b []byte, name string) string {
	d := xml.NewDecoder(strings.NewReader(string(b)))
	for {
		tok, e := d.Token()
		if e != nil {
			t.Fatal("missing style", name, e)
		}
		start, ok := tok.(xml.StartElement)
		if !ok || start.Name.Local != "style" {
			continue
		}
		for _, a := range start.Attr {
			if a.Value == name {
				var content struct {
					Raw string `xml:",innerxml"`
				}
				if e := d.DecodeElement(&content, &start); e != nil {
					t.Fatal(e)
				}
				return content.Raw
			}
		}
	}
}

func requireCreditTokens(t *testing.T, s string, values ...string) {
	t.Helper()
	for _, v := range values {
		if !strings.Contains(s, v) {
			t.Errorf("missing %q in exported document", v)
		}
	}
}

func TestAT095SignaturePagination(t *testing.T) {
	dir := t.TempDir()
	bin := buildFontCLI(t)
	writeFile(t, filepath.Join(dir, "script.yaml"), "folio:\n  manuscript:\n    page: a5\n    margin: 20mm\n    title-page: {enabled: false}\n    toc: {enabled: false}\n    font: {size: 12pt}\n")
	input, out := filepath.Join(dir, "book.md"), filepath.Join(dir, "proof.pdf")
	render := func(src string) []string {
		writeFile(t, input, src)
		if msg, e := epubConvert(t, bin, dir, input, out); e != nil {
			t.Fatal(e, msg)
		}
		return strings.Split(creditText(t, out), "\f")
	}
	var filler string
	for i := 0; i < 60; i++ {
		filler += fmt.Sprintf("Row%03d\n\n", i)
	}
	control := render(filler)
	first := strings.Count(control[0], "Row")
	if first < 5 || first >= 60 {
		t.Fatalf("invalid fixture %d", first)
	}
	sig := "::: signature\nSigned\nWriter\n:::"
	pages := render(strings.Repeat("Row\n\n", first-1) + "Closing\n\n" + sig)
	if len(pages) < 2 || !strings.Contains(pages[1], "Closing") || !strings.Contains(pages[1], "Writer") {
		t.Errorf("pair split %q", pages)
	}
	pages = render(strings.Repeat("extended paragraph ", 240) + "\n\n" + sig)
	for _, page := range pages {
		if strings.Contains(page, "Signed") != strings.Contains(page, "Writer") {
			t.Error("short signature split")
		}
	}
	pages = render("Closing\n\n::: signature\n" + strings.ReplaceAll(filler, "\n\n", "\n") + ":::\n")
	if len(pages) < 3 {
		t.Error("oversized signature did not span pages")
	}
	words := inlinePDFWords(t, out)
	for i := 0; i < 60; i++ {
		k := fmt.Sprintf("Row%03d", i)
		if strings.Count(strings.Join(pages, ""), k) != 1 || words[k].YMax > 540 {
			t.Fatalf("clipped or lost %s", k)
		}
	}
	for _, ext := range []string{"docx", "odt", "epub"} {
		writeFile(t, input, "---\ntitle: Proof\n---\n# Journey\n\n## Arrival\n\nClose\n\n"+sig+"\n\n***\n\n"+sig+"\n\n"+sig+"\n\nLast\n")
		next := filepath.Join(dir, "next.md")
		writeFile(t, next, sig+"\n")
		path := filepath.Join(dir, "proof."+ext)
		if msg, e := epubConvert(t, bin, dir, input, next, path); e != nil {
			t.Fatal(e, msg)
		}
		files := logoMembers(t, path)
		if ext == "epub" {
			_, body, _, _ := inspectEpub(t, path)
			if strings.Count(body, "folio-before-signature") != 1 {
				t.Error("unexpected EPUB attachment")
			}
		} else {
			content := "word/document.xml"
			if ext == "odt" {
				content = "content.xml"
			}
			if strings.Count(string(files[content]), "BeforeSignature") != 1 {
				t.Errorf("%s predecessor attachment", ext)
			}
		}
	}
}

// Compare on the same page with all surrounding paragraph settings held fixed.
func TestAT095SignatureSpacing(t *testing.T) {
	dir := t.TempDir()
	bin := buildFontCLI(t)
	input, out := filepath.Join(dir, "book.md"), filepath.Join(dir, "proof.pdf")
	writeFile(t, input, "Closing\n::: signature\nGuest <Editor>\\\n\nSecond\n:::\nFollowing\n")
	measure := func(before, after string) [2]float64 {
		writeFile(t, filepath.Join(dir, "script.yaml"), fmt.Sprintf("folio:\n  manuscript:\n    font: {size: 12pt}\n    signature: {font: {size: 0.9em}, space-before: %s, space-after: %s}\n", before, after))
		if msg, e := epubConvert(t, bin, dir, input, out); e != nil {
			t.Fatal(e, msg)
		}
		words := inlinePDFWords(t, out)
		for _, key := range []string{"Closing", "Guest", "<Editor>", "Second", "Following"} {
			if words[key].Text == "" {
				t.Fatalf("missing %s in %q", key, creditText(t, out))
			}
		}
		return [2]float64{words["Guest"].YMin - words["Closing"].YMin, words["Following"].YMin - words["Second"].YMin}
	}
	zero, custom := measure("0em", "0mm"), measure("1.5em", "2mm")
	if math.Abs(custom[0]-zero[0]-16.2) > 0.5 || math.Abs(custom[1]-zero[1]-72*2/25.4) > 0.5 {
		t.Errorf("signature gaps: zero %v custom %v", zero, custom)
	}
}

func TestSignaturePercentExports(t *testing.T) {
	bin := buildFontCLI(t)
	dir := t.TempDir()
	input := filepath.Join(dir, "book.md")
	writeFile(t, input, "---\ntitle: Proof\nauthor: Writer\n---\n\n## Chapter\n\nClosing\n\n::: signature\nGuestmark\n:::\n")
	writeFile(t, filepath.Join(dir, "script.yaml"), "folio:\n  margin: 0.5in\n  manuscript:\n    page: 6x9in\n    gutter: 0.5in\n    signature: {align: left, indent: 50%}\n")
	for _, ext := range []string{"pdf", "typ", "docx", "odt", "epub"} {
		t.Run(ext, func(t *testing.T) {
			out := filepath.Join(dir, "result."+ext)
			if msg, err := epubConvert(t, bin, dir, input, out); err != nil {
				t.Fatal(err, msg)
			}
			if ext == "typ" {
				commandOutput(t, exec.Command("typst", "compile", out, out+".pdf"))
				out += ".pdf"
			}
			if strings.HasSuffix(out, ".pdf") {
				words := inlinePDFWords(t, out)
				if words["Closing"].Text == "" || math.Abs(words["Guestmark"].XMin-words["Closing"].XMin-162) > 1 {
					t.Errorf("signature %+v closing %+v", words["Guestmark"], words["Closing"])
				}
				return
			}
			files := logoMembers(t, out)
			switch ext {
			case "docx":
				requireCreditTokens(t, creditStyle(t, files["word/styles.xml"], "FolioSignature"), `left="3240"`)
			case "odt":
				requireCreditTokens(t, creditStyle(t, files["styles.xml"], "FolioSignature"), `margin-left="162pt"`)
			case "epub":
				var css string
				for name, b := range files {
					if strings.HasSuffix(name, ".css") {
						css += string(b)
					}
				}
				requireCreditTokens(t, css, "margin: 1.5em 0% 0em 50%")
			}
		})
	}
}
