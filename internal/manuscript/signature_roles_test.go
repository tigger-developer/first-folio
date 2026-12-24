//go:build folio_acceptance

// ABOUTME: Exercises optional name and tagline typography on actual manuscript exports.
// ABOUTME: Distinguishes the first visible line from following credentials and prose.
package manuscript

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAT097SignatureLineFonts(t *testing.T) {
	bin := buildFontCLI(t)
	t.Run("tagline-only", func(t *testing.T) {
		dir := t.TempDir()
		input, path := filepath.Join(dir, "credit.md"), filepath.Join(dir, "credit.pdf")
		writeFile(t, input, "---\ntitle: Credit\n---\n# Foreword\n\n::: signature\n**Guestmark**\nCredential\n:::\n")
		writeFile(t, filepath.Join(dir, "script.yaml"), "folio:\n  manuscript:\n    signature:\n      font: {size: 10pt, case: upper}\n      tagline:\n        font: {size: 0.8em, case: as-written}\n")
		if msg, err := epubConvert(t, bin, dir, input, path); err != nil {
			t.Fatal(err, msg)
		}
		entries := extractFontPDF(t, path)
		name, tag := findFontEntry(t, entries, "GUESTMARK"), findFontEntry(t, entries, "Credential")
		if !name.Bold || name.Size != 15 || tag.Size != 12 || tag.Bold {
			t.Fatalf("name=%+v tagline=%+v", name, tag)
		}
	})
	for format, src := range map[string]string{
		"md":  "---\ntitle: Proof\n---\n# Foreword\n\nClosing\n\n::: signature\n\nGuestmark\nCredential\n\nThirdmark\n:::\n\nFollowing",
		"org": "#+TITLE: Proof\n* Foreword\n\nClosing\n\n#+BEGIN_SIGNATURE\n\nGuestmark\nCredential\n\nThirdmark\n#+END_SIGNATURE\n\nFollowing",
	} {
		for _, ext := range []string{"pdf", "typ", "docx", "odt", "epub"} {
			t.Run(format+"/"+ext, func(t *testing.T) {
				dir := t.TempDir()
				input, path := filepath.Join(dir, "book."+format), filepath.Join(dir, "book."+ext)
				writeFile(t, input, src+"\n")
				writeFile(t, filepath.Join(dir, "script.yaml"), "folio:\n  manuscript:\n    font: {size: 12pt}\n    signature:\n      font: {size: 10pt}\n      name:\n        font: {weight: bold, case: upper}\n      tagline:\n        font: {size: 0.9em, style: italic}\n")
				if msg, err := epubConvert(t, bin, dir, input, path); err != nil {
					t.Fatal(err, msg)
				}
				if ext == "typ" {
					commandOutput(t, exec.Command("typst", "compile", path, path+".pdf"))
					path += ".pdf"
				}
				if strings.HasSuffix(path, ".pdf") {
					entries := extractFontPDF(t, path)
					name := findFontEntry(t, entries, "GUESTMARK")
					if name.Size != 15 || !name.Bold {
						t.Errorf("name: %+v", name)
					}
					for _, key := range []string{"Credential", "Thirdmark"} {
						tag := findFontEntry(t, entries, key)
						if tag.Size < 13 || tag.Size > 14 || !strings.Contains(readFile(t, filepath.Join(dir, "output.xml")), "<i>"+key+"</i>") {
							t.Errorf("tag: %+v", tag)
						}
					}
					if f := findFontEntry(t, entries, "Following"); f.Size != 18 || f.Bold {
						t.Errorf("prose: %+v", f)
					}
					return
				}
				files := logoMembers(t, path)
				switch ext {
				case "epub":
					_, body, _, _ := inspectEpub(t, path)
					requireCreditTokens(t, body, "folio-credit-name", "folio-credit-tagline", "Guestmark", "Thirdmark")
					for k, v := range files {
						if strings.HasSuffix(k, ".css") && strings.Contains(string(v), ".folio-credit-tagline") {
							requireCreditTokens(t, string(v), "0.9em", "italic", "uppercase", "bold")
							return
						}
					}
					t.Error("no scoped tagline CSS")
				case "docx":
					requireCreditTokens(t, string(files["word/document.xml"]), "FolioSignatureName", "FolioSignatureTagline", "GUESTMARK", "Following")
					requireCreditTokens(t, creditStyle(t, files["word/styles.xml"], "FolioSignatureTagline"), `val="18"`, `i w:val="true"`)
				case "odt":
					requireCreditTokens(t, string(files["content.xml"]), "FolioSignatureName", "FolioSignatureTagline", "Following")
					requireCreditTokens(t, creditStyle(t, files["styles.xml"], "FolioSignatureTagline"), `font-size="9pt"`, `font-style="italic"`)
				}
			})
		}
	}
}
