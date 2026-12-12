//go:build folio_acceptance

// ABOUTME: Runs EPUBCheck against real multi-source Org and Markdown publications.
// ABOUTME: Checks navigation, cover, publisher mark and complete publication resources.
package manuscript

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAT088PublishedBook(t *testing.T) {
	bin := buildFontCLI(t)
	for _, ext := range []string{"md", "org"} {
		t.Run(ext, func(t *testing.T) {
			dir := t.TempDir()
			inputs := epubBook(t, ext, dir)
			out := filepath.Join(dir, "book.epub")
			cover := logoFixture(t, "jpg")
			logo := logoFixture(t, "png")
			writeFile(t, filepath.Join(dir, "cover.jpg"), string(cover))
			writeFile(t, filepath.Join(dir, "logo.png"), string(logo))
			sizeSetting := ""
			wantWidth := "width: 62.362pt" // 22 mm on the landscape fixture.
			if ext == "org" {
				sizeSetting = "    size: 25.4mm\n"
				wantWidth = "width: 72.000pt"
			}
			writeFile(t, filepath.Join(dir, "script.yaml"), "folio:\n  cover-image:\n    path: cover.jpg\n  publisher-logo:\n    enabled: true\n    path: logo.png\n"+sizeSetting)
			if msg, err := epubConvert(t, bin, dir, append(inputs, out)...); err != nil {
				t.Fatal(err, msg)
			}
			raw, err := exec.Command("epubcheck", "--failonwarnings", out).CombinedOutput()
			if err != nil {
				t.Fatalf("EPUBCheck: %v %s", err, raw)
			}
			_, body, nav, ncx := inspectEpub(t, out)
			if !strings.Contains(body, wantWidth) {
				t.Errorf("publisher width %q missing from EPUB title page", wantWidth)
			}
			if !strings.Contains(body, "Cover of Orchard") || !strings.Contains(body, "Publisher logo") || nav == "" || ncx == "" {
				t.Error("missing artwork descriptions or navigation")
			}
			for _, art := range [][]byte{logo, cover} {
				count := 0
				for _, v := range logoMembers(t, out) {
					if bytes.Equal(v, art) {
						count++
					}
				}
				if count != 1 {
					t.Errorf("original image occurs %d times", count)
				}
			}
		})
	}
}
