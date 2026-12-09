// ABOUTME: Defines W040's exact structural boundary for embedded Org letter subtrees.
// ABOUTME: Checks complete exclusion, near misses, resumption, noexport composition, and line stability.
package source

import (
	"strings"
	"testing"
)

func TestRT040_1SharedLetterBoundaryFiltersCompleteSubtrees(t *testing.T) {
	tests := []struct {
		name   string
		source string
		keep   []string
		drop   []string
	}{
		{
			name: "beginning middle and multiple tags",
			source: strings.Join([]string{
				"#+AUTHOR: PUBLIC-AUTHOR",
				"* Initial letters :draft:letter:",
				"#+PRIVATE: hidden-keyword",
				"** Subject :subject:",
				"PRIVATE-BEGINNING",
				"| PRIVATE-TABLE | PRIVATE-CELL |",
				"[fn:private] PRIVATE-NOTE-FIRST",
				"  PRIVATE-NOTE-SECOND",
				"",
				"  PRIVATE-NOTE-THIRD",
				"* ACT ONE",
				"** Scene",
				"PUBLIC-BEFORE",
				"* More letters :letter:",
				"PRIVATE-MIDDLE",
				"*** Recipient :to:",
				"* ACT TWO",
				"PUBLIC-AFTER",
			}, "\n"),
			keep: []string{"PUBLIC-AUTHOR", "* ACT ONE", "PUBLIC-BEFORE", "* ACT TWO", "PUBLIC-AFTER"},
			drop: []string{"Initial letters", "hidden-keyword", "PRIVATE-BEGINNING", "PRIVATE-TABLE", "PRIVATE-CELL", "PRIVATE-NOTE-FIRST", "PRIVATE-NOTE-SECOND", "PRIVATE-NOTE-THIRD", "More letters", "PRIVATE-MIDDLE", "Recipient"},
		},
		{
			name: "terminal end of file",
			source: strings.Join([]string{
				"* PUBLIC PART",
				"PUBLIC-END-BOUNDARY",
				"* Letters :letter:",
				"PRIVATE-AT-END",
			}, "\n"),
			keep: []string{"PUBLIC PART", "PUBLIC-END-BOUNDARY"},
			drop: []string{"* Letters", "PRIVATE-AT-END"},
		},
		{
			name:   "line terminators remain byte stable",
			source: "PUBLIC-CRLF\r\n* Letters :letter:\r\nPRIVATE-CRLF\r\n* ACT TWO\r\nPUBLIC-AFTER-CRLF\r\n",
			keep:   []string{"PUBLIC-CRLF\r\n\r\n\r\n* ACT TWO\r\nPUBLIC-AFTER-CRLF\r\n"},
			drop:   []string{"Letters", "PRIVATE-CRLF"},
		},
		{
			name: "near misses remain",
			source: strings.Join([]string{
				"* A :letter: within title text",
				"PUBLIC-TITLE-TEXT",
				"* Similar tag :letters:",
				"PUBLIC-SIMILAR-TAG",
				"* Malformed tag group :letter::",
				"PUBLIC-MALFORMED-TAG",
				"* ACT ONE",
				"** Lower heading :letter:",
				"PUBLIC-LOWER-TAG",
			}, "\n"),
			keep: []string{"A :letter: within title text", "PUBLIC-TITLE-TEXT", "Similar tag", "PUBLIC-SIMILAR-TAG", "Malformed tag group", "PUBLIC-MALFORMED-TAG", "Lower heading", "PUBLIC-LOWER-TAG"},
		},
		{
			name: "noexport content is not reclassified",
			source: strings.Join([]string{
				"* ACT ONE",
				"** Private notes :noexport:",
				"NOEXPORT-STAYS-FOR-ITS-OWNER",
				"* Letters :letter:",
				"PRIVATE-LETTER",
				"* ACT TWO",
				"PUBLIC-RESUMED",
			}, "\n"),
			keep: []string{"Private notes :noexport:", "NOEXPORT-STAYS-FOR-ITS-OWNER", "PUBLIC-RESUMED"},
			drop: []string{"PRIVATE-LETTER"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := ExcludeOrgLetterSubtrees(test.source)
			if strings.Count(got, "\n") != strings.Count(test.source, "\n") {
				t.Fatalf("line count changed:\nsource=%q\nfiltered=%q", test.source, got)
			}
			for _, marker := range test.keep {
				if !strings.Contains(got, marker) {
					t.Errorf("eligible marker %q missing:\n%s", marker, got)
				}
			}
			for _, marker := range test.drop {
				if strings.Contains(got, marker) {
					t.Errorf("private marker %q leaked:\n%s", marker, got)
				}
			}
		})
	}
}
