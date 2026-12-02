// ABOUTME: Exercises W040 letter exclusion through the shared Org play parser.
// ABOUTME: Prevents private headings, metadata, tables, footnotes, and intro content from becoming events.
package play

import (
	"fmt"
	"strings"
	"testing"
)

func TestRT040_1OrgPlayParserExcludesLetterSubtreesBeforeClassification(t *testing.T) {
	source := `#+TITLE: PUBLIC-TITLE
* Letters :letter:
#+AUTHOR: PRIVATE-AUTHOR
** PRIVATE-SUBJECT :subject:
PRIVATE-BODY[fn:private]
| PRIVATE-TABLE | PRIVATE-CELL |
*** PRIVATE-RECIPIENT :to:
[fn:private] PRIVATE-NOTE-FIRST
  PRIVATE-NOTE-SECOND

  PRIVATE-NOTE-THIRD
* Synopsis
PUBLIC-INTRO
* ACT ONE
** Scene
**** CÁIT
PUBLIC-DIALOGUE
* More letters :draft:letter:
PRIVATE-SECOND
* ACT TWO
** Scene
**** CÁIT
PUBLIC-AFTER
`
	doc, _, err := Parse(FormatOrg, source, "combined.org")
	if err != nil {
		t.Fatal(err)
	}
	var flattened strings.Builder
	for key, value := range doc.Metadata {
		fmt.Fprintf(&flattened, "%s=%s\n", key, value)
	}
	for _, event := range doc.Events {
		fmt.Fprintf(&flattened, "%s|%s|%s|%s|%v\n", event.Kind, event.Key, event.Name, event.Text, event.Paragraphs)
	}
	got := flattened.String()
	for _, marker := range []string{"PUBLIC-TITLE", "PUBLIC-INTRO", "PUBLIC-DIALOGUE", "PUBLIC-AFTER"} {
		if !strings.Contains(got, marker) {
			t.Errorf("public marker %q missing:\n%s", marker, got)
		}
	}
	for _, marker := range []string{"PRIVATE-AUTHOR", "PRIVATE-SUBJECT", "PRIVATE-BODY", "PRIVATE-TABLE", "PRIVATE-CELL", "PRIVATE-RECIPIENT", "PRIVATE-NOTE-FIRST", "PRIVATE-NOTE-SECOND", "PRIVATE-NOTE-THIRD", "PRIVATE-SECOND"} {
		if strings.Contains(got, marker) {
			t.Errorf("private marker %q leaked:\n%s", marker, got)
		}
	}
}
