// ABOUTME: Checks licensed XCharter assets and their selection in finished documents.
// ABOUTME: Exercises the same command boundary with system Typst fonts disabled.
package app

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	folio "github.com/tigger-developer/first-folio"
	"github.com/tigger-developer/first-folio/internal/office"
)

func TestRT102_1Inventory(t *testing.T) {
	expected := map[string]string{
		"XCharter-Bold.otf":       "baf595556bbd65749a83b41034c900a8d7f8f5b2a1aa24314319501fdcacce9b",
		"XCharter-BoldItalic.otf": "255d912eb1d70aac000a27ad3ee6c8082e7dbc004083b1a86526bcff472b50a9",
		"XCharter-Italic.otf":     "46100192810480a54dd287e8b3966d5bccf4603ba008d9c8f6bdbe562c6a134b",
		"XCharter-Roman.otf":      "e5d22b0f417a0a3e22ee2d7ef10d2e8bba1397066ac3de44e3e3b34e6e56c601",
		"LICENSE.txt":             "6f9e614f8661d7c2866e99a7f9fc61d53f7cbebe0d9842ce138cac73fff57b14",
	}
	entries, err := fs.ReadDir(folio.Assets, "fonts/xcharter")
	if err != nil || len(entries) != len(expected) {
		t.Fatalf("XCharter inventory %v: %v", entries, err)
	}
	dir := t.TempDir()
	for _, e := range entries {
		raw, err := folio.Assets.ReadFile("fonts/xcharter/" + e.Name())
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != expected[e.Name()] {
			t.Fatalf("unexpected asset %s: %v", e.Name(), err)
		}
		if strings.HasSuffix(e.Name(), ".otf") {
			// A distinct, still parseable face in the same style slot.
			if err := os.WriteFile(filepath.Join(dir, e.Name()), append(raw, 0), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, dirs := range [][]string{nil, {dir}} {
		faces, warnings := office.ResolveFonts([]string{"XCharter"}, dirs)
		if len(faces) != 4 || len(warnings) > 0 {
			t.Fatalf("got %d faces, %v", len(faces), warnings)
		}
		seen := map[string]bool{}
		for _, face := range faces {
			digest := fmt.Sprintf("%x", sha256.Sum256(face.Raw))
			seen[digest] = true
		}
		for name, digest := range expected {
			if strings.HasSuffix(name, ".otf") && !seen[digest] {
				t.Errorf("missing bundled %s", name)
			}
		}
	}
	for _, family := range []string{"Iosevka Publish", "Iosevka Publish Extended"} {
		if faces, warnings := office.ResolveFonts([]string{family}, nil); len(faces) != 4 || len(warnings) > 0 {
			t.Fatalf("%s: %d faces, %v", family, len(faces), warnings)
		}
	}
	if faces, warnings := office.ResolveFonts([]string{"Missing W102"}, nil); len(faces) != 0 || len(warnings) == 0 {
		t.Fatal("missing family did not warn")
	}
}
func TestAT102_1Render(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("TYPST_FONT_PATHS", "")
	t.Setenv("TYPST_IGNORE_SYSTEM_FONTS", "true")
	dir := t.TempDir()
	input := proseSource(t, dir, "book.md", "---\ntitle: Proof\nauthor: Writer\n---\n\n## Chapter\n\nRoman *Italic* **Bold** ***Both***.\n")
	for _, ext := range []string{"pdf", "docx", "odt", "epub", "control"} {
		t.Run(ext, func(t *testing.T) {
			family := "XCharter"
			if ext == "control" {
				family = "Iosevka Publish"
				ext = "pdf"
			}
			proseSource(t, dir, "script.yaml", fmt.Sprintf("folio:\n  manuscript:\n    font: {family: %s}\n    title-page:\n      title:\n        font: {family: %s, weight: regular, style: italic}\n", family, family))
			dst := filepath.Join(dir, family+"."+ext)
			if code, _, diag := runApp(t, "manuscript", input, dst); code != 0 || strings.Contains(diag, `"XCharter"`) {
				t.Fatalf("%d: %s", code, diag)
			}
			if ext == "pdf" {
				fonts := proseTool(t, "pdffonts", dst)
				if family != "XCharter" {
					if strings.Contains(fonts, "XCharter") || !strings.Contains(fonts, "Iosevka-Publish") {
						t.Error(fonts)
					}
					return
				}
				for _, name := range []string{"Roman", "Italic", "Bold", "BoldItalic"} {
					if !strings.Contains(fonts, "XCharter-"+name+"-") || strings.Contains(fonts, "Slanted") {
						t.Fatalf("expected genuine %s: %s", name, fonts)
					}
				}
				return
			}
			raw, err := os.ReadFile(dst)
			if err != nil {
				t.Fatal(err)
			}
			files := officeFontMembers(t, raw)
			if ext != "epub" {
				assertFontFaces(t, ext, files, officePackage(t, raw), "XCharter", func(face string) string {
					if face == "Regular" {
						face = "Roman"
					}
					return "fonts/xcharter/XCharter-" + face + ".otf"
				})
				return
			}
			italic, err := folio.Assets.ReadFile("fonts/xcharter/XCharter-Italic.otf")
			if err != nil {
				t.Fatal(err)
			}
			var css, alias string
			for name, b := range files {
				if strings.HasSuffix(name, ".css") {
					css += string(b)
				}
				if bytes.Equal(b, italic) {
					alias = strings.TrimSuffix(filepath.Base(name), ".otf")
				}
			}
			if alias == "" || !strings.Contains(css, "#folio-title > h1 { font-family: "+alias+";") || !strings.Contains(css, "font-family: "+alias+"; src: url('../fonts/"+alias+".otf')") || strings.Contains(css, "body { font-family: FolioFace") {
				t.Fatalf("EPUB title mapping %q: %s", alias, css)
			}
		})
	}
}
