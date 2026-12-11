//go:build folio_acceptance

// ABOUTME: Exercises publisher-logo output with the real compiler and package writers.
// ABOUTME: Checks live text, embedded artwork and publication failure.
package manuscript

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAT087RenderedLogo(t *testing.T) {
	bin := buildFontCLI(t)
	for _, srcExt := range []string{"md", "org"} {
		for _, assetExt := range []string{"jpg", "png", "svg"} {
			dir := t.TempDir()
			src := logoSource(t, dir, srcExt)
			name := "art." + assetExt
			raw := logoFixture(t, assetExt)
			writeFile(t, filepath.Join(dir, name), string(raw))
			logoConfig(t, dir, name, "    size: 30mm\n    space-before: 4mm\n")
			for _, ext := range []string{"pdf", "docx", "odt"} {
				t.Run(srcExt+"-"+assetExt+"-"+ext, func(t *testing.T) {
					out := filepath.Join(dir, "book."+ext)
					if b, e := logoRun(t, bin, dir, "manuscript", src, out); e != nil {
						t.Fatalf("%v %s", e, b)
					}
					if ext == "pdf" {
						pix, e := exec.Command("pdftoppm", "-f", "1", "-l", "1", "-r", "72", "-singlefile", out).Output()
						if e != nil {
							t.Fatal(e)
						}
						n := 0
						for i := 0; i+2 < len(pix); i++ {
							if pix[i] > 170 && pix[i+1] < 65 && pix[i+2] > 70 && pix[i+2] < 175 {
								n++
							}
						}
						if n < 100 {
							t.Errorf("logo pixels %d", n)
						}
					} else {
						parts := logoMembers(t, out)
						matches := 0
						for _, p := range parts {
							if bytes.Equal(p, raw) {
								matches++
							}
						}
						if matches != 1 {
							t.Errorf("embedded original parts = %d", matches)
						}
					}
					text := w086RenderedText(t, out)
					for _, v := range []string{"LogoProbe", "AuthorProbe", "CountProbe"} {
						if !strings.Contains(text, v) {
							t.Errorf("missing live text %s", v)
						}
					}
				})
			}
		}
	}
}
func TestAT087FailurePreservesOutput(t *testing.T) {
	bin := buildFontCLI(t)
	dir := t.TempDir()
	src := logoSource(t, dir, "md")
	writeFile(t, filepath.Join(dir, "art.svg"), logoSVG)
	writeFile(t, filepath.Join(dir, "bad.svg"), strings.Replace(logoSVG, "</svg>", "<script/></svg>", 1))
	for _, c := range []struct{ name, fields, key string }{{"missing.svg", "", "path"}, {"bad.svg", "", "path"}, {"art.svg", "    size: -1mm\n", "size"}, {"art.svg", "    space-before: -1mm\n", "space-before"}} {
		logoConfig(t, dir, c.name, c.fields)
		for _, ext := range []string{"pdf", "docx", "odt"} {
			out := filepath.Join(dir, "existing."+ext)
			writeFile(t, out, "prior")
			b, e := logoRun(t, bin, dir, "manuscript", src, out)
			if e == nil || !strings.Contains(b, "folio.publisher-logo."+c.key) {
				t.Errorf("%s %s: %v %s", ext, c.key, e, b)
			}
			p, e := os.ReadFile(out)
			if e != nil || string(p) != "prior" {
				t.Errorf("%s target replaced", ext)
			}
		}
	}
}
