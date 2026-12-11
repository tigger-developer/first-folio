//go:build folio_acceptance

// ABOUTME: Exercises publisher-logo output with the real compiler and package writers.
// ABOUTME: Checks live text, embedded artwork and publication failure.
package manuscript

import (
	"bytes"
	"image"
	"image/png"
	"math"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

func checkLogoPage(t *testing.T, path, format string) {
	t.Helper()
	raw, e := exec.Command("pdftoppm", "-f", "1", "-l", "1", "-r", "72", "-png", "-singlefile", path).Output()
	if e != nil {
		t.Fatal(e)
	}
	img, e := png.Decode(bytes.NewReader(raw))
	if e != nil {
		t.Fatal(e)
	}
	box := image.Rectangle{}
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if r > 170*257 && g < 65*257 && b > 70*257 && b < 175*257 {
				box = box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	// Artwork includes a known transparent border. The SVG fixture starts at (0,0).
	left, top, w, h := 5., 5., 110., 50.
	if format == "svg" {
		left, top, w, h = 0, 0, 100, 50
	}
	scale := 30 * pointsPerMillimetre / 120
	if math.Abs(float64(box.Dx())-w*scale) > 2 || math.Abs(float64(box.Dy())-h*scale) > 2 {
		t.Fatalf("painted logo bounds %v, want %.1f x %.1f", box, w*scale, h*scale)
	}
	centre := float64(box.Min.X) - left*scale + 60*scale
	if math.Abs(centre-float64(img.Bounds().Dx())/2) > 3 {
		t.Errorf("logo centre %.2f on page width %d", centre, img.Bounds().Dx())
	}
	page := firstPDFBBoxPage(t, commandOutput(t, exec.Command("pdftotext", "-f", "1", "-l", "1", "-bbox", path, "-")))
	counts := map[string]int{}
	for _, word := range page.Words {
		counts[word.Text]++
		if word.Text == "CountProbe" && word.YMax < float64(box.Max.Y) {
			t.Error("count moved above logo")
		}
	}
	for _, field := range []string{"LogoProbe", "AuthorProbe", "CountProbe"} {
		if counts[field] != 1 {
			t.Errorf("%s count on title page = %d", field, counts[field])
		}
	}
	for _, word := range page.Words {
		if word.Text == "AuthorProbe" {
			gap := float64(box.Min.Y) - top*scale - word.YMax
			if math.Abs(gap-4*pointsPerMillimetre) > 5 {
				t.Errorf("visible gap %.1f pt", gap)
			}
			return
		}
	}
	t.Error("author absent on logo page")
}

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
						checkLogoPage(t, out, assetExt)
					} else {
						parts := logoMembers(t, out)
						matches := 0
						for member, p := range parts {
							if bytes.Equal(p, raw) {
								matches++
								mediaType := map[string]string{"jpg": "image/jpeg", "png": "image/png", "svg": "image/svg+xml"}[assetExt]
								if ext == "odt" {
									if !bytes.Contains(parts["META-INF/manifest.xml"], []byte(member)) || !bytes.Contains(parts["META-INF/manifest.xml"], []byte(mediaType)) || !bytes.Contains(parts["content.xml"], []byte(member)) {
										t.Errorf("ODT resource %s missing from manifest or frame", member)
									}
								} else if !bytes.Contains(parts["[Content_Types].xml"], []byte(mediaType)) || !bytes.Contains(parts["word/_rels/document.xml.rels"], []byte(path.Base(member))) {
									t.Errorf("DOCX media %s missing relationship or media type", member)
								}
							}
						}
						if matches != 1 {
							t.Errorf("embedded original parts = %d", matches)
						}
						renderDir := t.TempDir()
						profile := url.URL{Scheme: "file", Path: t.TempDir()}
						cmd := exec.Command("soffice", "-env:UserInstallation="+profile.String(), "--headless", "--convert-to", "pdf", "--outdir", renderDir, out)
						if msg, err := cmd.CombinedOutput(); err != nil {
							t.Fatalf("opening generated %s: %v %s", ext, err, msg)
						}
						checkLogoPage(t, filepath.Join(renderDir, "book.pdf"), assetExt)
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
	writeFile(t, filepath.Join(dir, "bad.svg"), strings.Replace(logoSVG, "</svg>", "<script>PRIVATE_ARTWORK_MARKER</script></svg>", 1))
	for _, c := range []struct{ name, fields, key string }{{"missing.svg", "", "path"}, {"bad.svg", "", "path"}, {"art.svg", "    size: -1mm\n", "size"}, {"art.svg", "    space-before: -1mm\n", "space-before"}} {
		logoConfig(t, dir, c.name, c.fields)
		for _, ext := range []string{"pdf", "docx", "odt"} {
			out := filepath.Join(dir, "existing."+ext)
			writeFile(t, out, "prior")
			before, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			b, e := logoRun(t, bin, dir, "manuscript", src, out)
			after, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			if len(before) != len(after) {
				t.Errorf("conversion left extra files: %v", after)
			}
			if strings.Contains(b, "PRIVATE_ARTWORK_MARKER") {
				t.Error("diagnostic disclosed artwork")
			}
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
