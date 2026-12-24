// ABOUTME: Exercises local part and chapter numbering directives.
package manuscript

import "testing"

func TestUnnumberedHeadings(t *testing.T) {
	for format, src := range map[string]string{
		"markdown": "# Foreword <!-- unnumbered -->\n\n# Main\n\n## Character\n\n## Interlude <!-- unnumbered -->\n\n## Return\n",
		"org":      "* Foreword :unnumbered:\n* Main\n** Character\n** Interlude :unnumbered:\n** Return\n",
	} {
		doc, err := Parse(format, src)
		if err != nil {
			t.Fatal(err)
		}
		var numbers []int
		for _, b := range doc.Blocks {
			if b.Level > 0 {
				numbers = append(numbers, b.Number)
			}
		}
		want := []int{0, 1, 1, 0, 2}
		if len(numbers) != len(want) {
			t.Fatalf("%s: %v", format, numbers)
		}
		for i, n := range want {
			if numbers[i] != n {
				t.Errorf("%s heading %d: got %d want %d", format, i, numbers[i], n)
			}
		}
	}
}

func TestUnnumberedIsLocalWithinNotocBranch(t *testing.T) {
	for format, src := range map[string]string{
		"markdown": "# Part I: Foreword <!-- notoc --> <!-- unnumbered -->\n\n## Chapter 9: Child\n\n# Main\n\n## Chapter 3: End <!-- unnumbered --> <!-- notoc -->\n",
		"org":      "* Part I: Foreword :notoc:unnumbered:\n** Chapter 9: Child\n* Main\n** Chapter 3: End :unnumbered:notoc:\n",
	} {
		doc, err := Parse(format, src)
		if err != nil {
			t.Fatal(err)
		}
		var headings []Block
		for _, b := range doc.Blocks {
			if b.Level > 0 {
				headings = append(headings, b)
			}
		}
		if len(headings) != 4 {
			t.Fatalf("%s: %v", format, headings)
		}
		for i, b := range headings {
			if b.Unnumbered != (i == 0 || i == 3) || b.OmitContents != (i != 2) {
				t.Errorf("%s directive on %+v", format, b)
			}
		}
		hidden := false
		hc := HeadingConfig{ExplicitNumbering: "source", Prefix: "Chapter ", Suffix: "!", ShowName: &hidden}
		got := composeHeadingParts(headings[3], hc)
		if got.Full != "End" || got.Number != "" || got.Prefix != "" {
			t.Errorf("%s label %+v", format, got)
		}
		if got := formatChapterNumber(-1, 2, "I.1"); got != "2" {
			t.Errorf("numbered child of unnumbered part: %s", got)
		}
	}
}

func TestUnnumberedChapterLayout(t *testing.T) {
	for format, src := range map[string]string{
		"markdown": "# Foreword <!-- layout: chapter --> <!-- notoc --> <!-- unnumbered -->\n\nOpening.\n\n# Main\n\nBody.\n\n# Closing <!-- layout: chapter -->\n\nEnd.\n",
		"org":      "* Foreword :chapterlayout:notoc:unnumbered:\n\nOpening.\n\n* Main\n\nBody.\n\n* Closing :chapterlayout:\n\nEnd.\n",
	} {
		doc, err := Parse(format, src)
		if err != nil {
			t.Fatal(err)
		}
		if len(doc.Blocks) != 6 {
			t.Fatalf("%s: %+v", format, doc.Blocks)
		}
		for i, name := range []string{"Foreword", "Main", "Closing"} {
			b := doc.Blocks[2*i]
			if b.Kind != "part" || b.Name != name || b.Number != i || b.OmitContents != (i == 0) || b.Unnumbered != (i == 0) || doc.Blocks[2*i+1].ChapterOpening != (i != 1) {
				t.Errorf("%s: %+v", format, doc.Blocks[2*i:2*i+2])
			}
		}
	}
}

func TestUnnumberedOfficeChapterLayout(t *testing.T) {
	cfg, err := LoadConfig(t.TempDir(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	ms := &cfg.Folio.Manuscript
	ms.Part.BlankPageAfter = "true"
	ms.Chapter.BlankPageAfter = "false"
	ms.Chapter.SkipHeader = true
	ms.Part.SkipHeader = false
	ms.Chapter.Align = "left"
	ms.Part.Align = "center"
	for format, src := range map[string]string{
		"markdown": "# Foreword <!-- unnumbered --> <!-- layout: chapter -->\n\nOpening.\n\n# Main\n",
		"org":      "* Foreword :unnumbered:chapterlayout:\n\nOpening.\n\n* Main\n",
	} {
		doc, meta, err := parseOffice(format, src, nil)
		if err != nil {
			t.Fatal(err)
		}
		plan, err := officePlan(doc, meta, cfg)
		if err != nil {
			t.Fatal(err)
		}
		first, last := "FolioHeadingLevel1Instance0", "FolioHeadingLevel1Instance2"
		b := plan.Boundaries[first]
		if b.Fields["part"] != "Foreword" || b.Fields["chapter"] != "" || !b.SkipHeader || b.After != "false" || plan.Styles[first].Align != "left" || plan.Boundaries[last].After != "true" || plan.Styles[last].Align != "center" {
			t.Errorf("%s: %+v", format, plan.Boundaries)
		}
	}
}
