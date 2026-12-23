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
