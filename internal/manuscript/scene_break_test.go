// ABOUTME: Verify scene breaks across Pandoc writers and manuscript readers.
package manuscript

import (
	"strings"
	"testing"
)

func TestSceneBreakPandocWriters(t *testing.T) {
	for _, rule := range []string{"#horizontalrule", "#divider()"} {
		literal := "```text\n" + rule + "\n```"
		blocks, err := pandocTypstBlocks(literal + "\n\n" + rule + "\n\nAfter")
		if err != nil || len(blocks) != 3 || blocks[0].Text != literal || blocks[1].Kind != "scene-break" || blocks[2].Text != "After" {
			t.Errorf("%s: %+v %v", rule, blocks, err)
		}
	}
}

func TestSceneBreakSources(t *testing.T) {
	for format, src := range map[string]string{
		"markdown": "---\ntitle: Proof\n---\nBefore\n\n***\n\n---\n\n___\n\nAfter\n\n```text\n***\n---\n___\n```\n",
		"org":      "#+TITLE: Proof\nBefore\n\n-----\n\n_____\n\n_______\n\nAfter\n\n#+begin_src text\n-----\n_____\n#+end_src\n",
	} {
		doc, err := Parse(format, src)
		if err != nil {
			t.Errorf("%s: %v", format, err)
			continue
		}
		count := 0
		for _, b := range doc.Blocks {
			if b.Kind == "scene-break" {
				count++
			}
			if strings.Contains(b.Text, "FOLIOSECTIONBREAKTOKEN") {
				t.Errorf("literal rewritten: %+v", b)
			}
		}
		if count != 3 {
			t.Errorf("%s: %+v", format, doc.Blocks)
		}
		native, _, err := parseOffice(format, src, nil)
		if err != nil {
			t.Fatal(err)
		}
		count = 0
		for _, b := range native.Blocks {
			if b.Type == "HorizontalRule" {
				count++
			}
		}
		if count != 3 {
			t.Errorf("%s native: %+v", format, native.Blocks)
		}
	}
}
