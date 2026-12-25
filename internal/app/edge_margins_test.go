// ABOUTME: Verifies the same four shared page edges in three conversion modes.
// ABOUTME: Reads page properties from native DOCX and ODT exports.
package app

import (
	"path/filepath"
	"testing"
)

func TestRT100OfficeEdges(t *testing.T) {
	for _, format := range []string{"docx", "odt"} {
		for _, mode := range []string{"convert", "letter", "manuscript"} {
			t.Run(mode+"/"+format, func(t *testing.T) {
				dir := t.TempDir()
				t.Setenv("HOME", t.TempDir())
				proseSource(t, dir, "script.yaml", "folio:\n  margin: 45pt\n  margin-left: 55pt\n  margin-right: 60pt\n  margin-bottom: 65pt\n  page-header: {enabled: false}\n  page-footer: {enabled: false}\n  manuscript:\n    toc: {enabled: false}\n    title-page: {enabled: false}\n")
				target := filepath.Join(dir, "out."+format)
				input := officeSources[".org"]
				if mode == "manuscript" {
					input = "* Title\nBody\n"
				}
				if mode == "letter" {
					input = "#+AUTHOR: Author\n* Letters :letter:\n** Subject :subject:\nHello\n*** Recipient :to:\n**** Theatre :org:\n"
				}
				src := proseSource(t, dir, "source.org", input)
				args := []string{mode, src, target}
				if mode == "letter" {
					args = []string{mode, src, "--format", format}
					target = filepath.Join(dir, "letter-theatre."+format)
				}
				if status, _, msg := runApp(t, args...); status != 0 {
					t.Fatal(msg)
				}
				pkg := prosePackage(t, target, format)
				pages := pkg["styles.xml"]
				if format == "docx" {
					pages = pkg["word/document.xml"]
				}
				for edge, want := range map[string]float64{"left": 55, "right": 60, "top": 45, "bottom": 65} {
					officeAssertLength(t, []*officeXML{pages}, format, "pgMar", edge, "page-layout-properties", "margin-"+edge, want)
				}
			})
		}
	}
}

func TestRT100OrgMarginEdges(t *testing.T) {
	cfg, warnings, err := orgScriptSourceConfig("#+FOLIO.MARGIN-LEFT: 19mm\n#+FOLIO.MARGIN-BOTTOM: 13mm\n* Scene\n", "play.org")
	if err != nil || len(warnings) > 0 || cfg == nil {
		t.Fatalf("config %v warnings %v error %v", cfg, warnings, err)
	}
}
