// ABOUTME: Exercises manuscript quote migrations through the CLI and native styles.
// ABOUTME: Checks font inheritance and failures without relying on template text.
package app

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRT044_1QuoteLayers(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	global := filepath.Join(home, ".config", "first-folio")
	if err := os.MkdirAll(global, 0700); err != nil {
		t.Fatal(err)
	}
	const root = "folio:\n  manuscript:\n    "
	const old = "quoted-block-spacing: 6mm\n    quote-block-indent: 7pt"
	for i, c := range []struct {
		global, local, source string
		before, after, left   float64
		warnings              int
	}{
		{"", "", "", 6 * 72 / 25.4, 6 * 72 / 25.4, 0, 0},
		{"", "style: us", "", 6 * 72 / 25.4, 6 * 72 / 25.4, 0, 0},
		{old, old + "\n    quoted-block: {space-after: 0pt, indent: 2pt}", "", 6 * 72 / 25.4, 0, 2, 2},
		{old, "quoted-block: {space-after: 0pt, indent: 2pt}", "quoted-block-spacing: 3mm\n    quote-block-indent: 4pt", 3 * 72 / 25.4, 3 * 72 / 25.4, 4, 2},
		{"", old, "quoted-block: {space-before: 0pt, indent: 0em}", 0, 6 * 72 / 25.4, 0, 2},
		{"", "quoted-block: {space-before: 1pt, space-after: 2pt, indent: 3pt}", "", 1, 2, 3, 0},
	} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			proseSource(t, global, "script.yaml", root+"page: a4\n    "+c.global+"\n")
			proseSource(t, dir, "script.yaml", root+"paragraph-spacing: 0pt\n    "+c.local+"\n")
			src := proseSource(t, dir, "book.md", "---\n"+root+"toc: {enabled: false}\n    "+c.source+"\n---\nIntro\n\n> LayerProbe\n\nEnd\n")
			dst := filepath.Join(dir, "book.docx")
			status, _, diag := runApp(t, "manuscript", src, dst)
			if status != 0 {
				t.Fatal(diag)
			}
			if strings.Count(diag, "is deprecated") != c.warnings {
				t.Errorf("warnings %s", diag)
			}
			if c.warnings > 0 {
				for _, key := range []string{"quote-block-indent", "quoted-block-spacing", "quoted-block.indent", "quoted-block.space-before", "quoted-block.space-after"} {
					if !strings.Contains(diag, key) {
						t.Errorf("missing %s in %s", key, diag)
					}
				}
			}
			pkg := prosePackage(t, dst, "docx")
			for side, want := range map[string]float64{"before": c.before, "after": c.after} {
				if got := proseParagraphSpace(t, pkg, "docx", "LayerProbe", side); math.Abs(got-want) > 0.051 {
					t.Errorf("%s got %g want %g", side, got, want)
				}
			}
			p := officeParagraph(t, officeBody(t, pkg, "docx"), "LayerProbe")
			officeAssertLength(t, officeEffective(t, pkg, "docx", p), "docx", "ind", "left", "", "", c.left)
		})
	}
}

func TestRT044_2InvalidBlocks(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	src := proseSource(t, dir, "source.md", "Body.\n")
	for key, values := range map[string][]string{
		"quoted-block.indent":       {"-2pt", "null", "1", "1%", "{}"},
		"quoted-block.space-before": {"\"\"", "-1em", ".inf"},
		"quoted-block.space-after":  {"~", "high", "[]"},
		"quoted-block":              {"false"},
		"quoted-block-spacing":      {"bad"},
		"quote-block-indent":        {"-2em"},
		"code-block.font":           {"12pt", "null"},
		"code-block.font.unknown":   {"1pt"},
		"code-block.font.stretch":   {"bogus", "0%"},
		"code-block.font.family":    {"null"},
	} {
		for _, value := range values {
			path := strings.ReplaceAll(key, ".", ":\n      ")
			if strings.Count(key, ".") == 2 {
				path = strings.Replace(path, "font:\n      ", "font:\n        ", 1)
			}
			proseSource(t, dir, "script.yaml", "folio:\n  manuscript:\n    "+path+": "+value+"\n")
			out := proseSource(t, dir, "book.typ", "PRIOR")
			status, _, diag := runApp(t, "manuscript", src, out)
			data, err := os.ReadFile(out)
			if err != nil || string(data) != "PRIOR" || status == 0 || !strings.Contains(diag, "folio.manuscript."+key) {
				t.Errorf("%s=%s status %d preserved %v error %v: %s", key, value, status, string(data) == "PRIOR", err, diag)
			}
		}
	}
}
func TestRT044_2BlockFontCascade(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	proseSource(t, dir, "script.yaml", "folio:\n  mono: {font: {family: DejaVu Sans Mono, size: 9pt}}\n  manuscript:\n    code-block: {font: {weight: bold}}\n")
	src := proseSource(t, dir, "source.md", "---\nfolio:\n  mono: {font: {size: 11pt}}\n---\nInline `SmallProbe` here\n\n```\nBigProbe\n```\n")
	pkg := proseConvert(t, src, filepath.Join(dir, "out.docx"))
	for _, marker := range []string{"BigProbe", "SmallProbe"} {
		p := officeParagraph(t, officeBody(t, pkg, "docx"), marker)
		for _, r := range p.all("r") {
			if !strings.Contains(r.text(), marker) {
				continue
			}
			layers := officeEffective(t, pkg, "docx", p)
			for _, ref := range r.all("rStyle") {
				layers = append(layers, officeStyle(t, pkg, "docx", ref.attr("val")))
			}
			layers = append(layers, r)
			officeAssertEffective(t, layers, "rFonts", "ascii", "DejaVu Sans Mono")
			officeAssertEffective(t, layers, "sz", "val", "22")
			v, ok := officeEffectiveAttr(layers, "b", "val")
			if (ok && v != "0" && v != "false") != (marker == "BigProbe") {
				t.Errorf("%s bold=%q present=%v", marker, v, ok)
			}
		}
	}
}

// Older British preset copies have a bare code-block key with commented children.
// They must inherit the existing mono role without accepting an explicit null.
func TestRT044_2CopiedBlockPlaceholder(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	src := proseSource(t, dir, "book.md", "Before.\n\n> Quote\n")
	for _, tc := range []struct {
		value string
		valid bool
	}{{"\n      # space-before: 0.5em", true}, {" null", false}, {" ~", false}} {
		proseSource(t, dir, "script.yaml", "folio:\n  manuscript:\n    quote-block-indent: 2mm\n    quoted-block-spacing: 6mm\n    code-block:"+tc.value+"\n")
		target := proseSource(t, dir, "out.typ", "PRIOR")
		status, _, diag := runApp(t, "manuscript", src, target)
		raw, err := os.ReadFile(target)
		if err != nil || tc.valid != (status == 0) || tc.valid == (string(raw) == "PRIOR") || !tc.valid && !strings.Contains(diag, "folio.manuscript.code-block") {
			t.Errorf("code-block:%q status=%d err=%v %s", tc.value, status, err, diag)
		}
	}
}
