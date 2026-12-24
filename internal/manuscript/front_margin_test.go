// ABOUTME: Protects the front matter margin override and fallback.
// ABOUTME: Rejects invalid page geometry before output publication.
package manuscript

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRT098FrontMargin(t *testing.T) {
	for _, value := range []string{"-1mm", "bogus", "110mm", "20%", "12pt);panic()"} {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "script.yaml"), "folio:\n  manuscript:\n    page: a4\n    copyright: {margin: '"+value+"'}\n")
		if _, err := LoadConfig(dir, Options{}); err == nil || !strings.Contains(err.Error(), "copyright.margin") {
			t.Errorf("%s: %v", value, err)
		}
	}
}

func TestRT098FlowingPart(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "script.yaml"), "folio:\n  manuscript:\n    part: {margin: 65pt, page-break-before: false}\n")
	cfg, err := LoadConfig(dir, Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, blocks := range [][]Block{
		{{Kind: "paragraph", Text: "Intro"}, {Kind: "part", Name: "Inline"}, {Kind: "chapter", Name: "Next"}},
		{{Kind: "part", Name: "Inline"}, {Kind: "paragraph", Text: "Prose"}},
		{{Kind: "part", Name: "Afterword", ChapterLayout: true}},
	} {
		body, err := renderBlocks(blocks, cfg)
		if err != nil || strings.Contains(body, "65pt") {
			t.Errorf("part margin escaped onto shared page: %v %s", err, body)
		}
	}
}

func TestRT098TitleMarginEndsBeforeLooseProse(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "script.yaml"), "folio:\n  manuscript:\n    margin: 20mm\n    title-page: {margin: 30mm}\n    toc: {enabled: false, page-break-before: false}\n")
	cfg, err := LoadConfig(dir, Options{})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := officeLayout(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err = officeGeneratedMatter(&plan, Metadata{Title: "Proof"}, cfg); err != nil {
		t.Fatal(err)
	}
	last := officeBlockRole(plan.Document.Blocks[len(plan.Document.Blocks)-1])
	if !plan.Ends[last].Break {
		t.Fatal("no boundary to restore body geometry before unheaded prose")
	}
}
