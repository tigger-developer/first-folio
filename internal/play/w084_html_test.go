// ABOUTME: Specifies the W084 semantic HTML fragment and publication filters.
// ABOUTME: Parses generated fragments structurally instead of relying on source greps.
package play

import (
	"encoding/xml"
	"io"
	"strings"
	"testing"
)

type w084Element struct {
	name  string
	attrs map[string]string
	text  string
}

func TestRT084HTMLWriterPreservesSemanticContract(t *testing.T) {
	t.Parallel()
	doc := Document{
		Metadata: map[string]string{"title": "Last <Light>", "subtitle": "A Play", "author": "A. Writer", "date": "2026-12-09", "version": "v1"},
		Events: []Event{
			{Kind: EventCharacterTableStart, Text: "Players"},
			{Kind: EventCharacterTableRow, Name: "ALICE", Text: "A witness"},
			{Kind: EventCharacterTableEnd},
			{Kind: EventIntroHeader, Text: "Introduction"},
			{Kind: EventIntroText, Text: "Opening context."},
			{Kind: EventActHeader, Text: "ACT ONE"},
			{Kind: EventSceneHeader, Text: "Scene One"},
			{Kind: EventSceneIntro, Text: "A quiet room."},
			{Kind: EventStageDirection, Text: "ALICE enters."},
			{Kind: EventCharacter, Name: "ALICE", Direction: "softly"},
			{Kind: EventDialogue, Text: "First line.\nSecond line."},
			{Kind: EventSceneHeader, Text: "Scene One"},
			{Kind: EventCharacter, Name: "BOB"},
			{Kind: EventDialogue, Text: "Another speech."},
			{Kind: EventPropText, Text: "A red book"},
			{Kind: EventTransition, Text: "BLACKOUT"},
		},
	}
	for _, tc := range []struct{ style, directionClass string }{{"british", "folio-direction"}, {"us", "folio-direction"}, {"screenplay", "folio-action"}} {
		output, err := EmitHTML(doc, FormatOrg, tc.style)
		if err != nil {
			t.Fatalf("EmitHTML(%s): %v", tc.style, err)
		}
		elements := w084ParseFragment(t, output.Text)
		root := elements[0]
		if root.name != "article" || root.attrs["class"] != "folio-script" || root.attrs["data-folio-html"] != "1" || root.attrs["data-style"] != tc.style {
			t.Fatalf("root contract for %s: %#v", tc.style, root)
		}
		for _, class := range []string{"folio-cast", "folio-intro", "folio-act", "folio-scene", "folio-scene-intro", tc.directionClass, "folio-speech", "folio-cue", "folio-speaker", "folio-parenthetical", "folio-dialogue", "folio-prop", "folio-transition"} {
			if !w084HasClass(elements, class) {
				t.Errorf("%s missing class %s", tc.style, class)
			}
		}
		if strings.Count(output.Text, "(softly)") != 1 || !strings.Contains(output.Text, "First line.<br") {
			t.Errorf("speech grouping or line break incorrect:\n%s", output.Text)
		}
		if strings.Count(output.Text, `class="folio-scene"`) != 2 || strings.Count(output.Text, `class="folio-speech"`) != 2 {
			t.Errorf("repeated scenes or successive speeches merged:\n%s", output.Text)
		}
		for _, prohibited := range []string{"<html", "<head>", "<style", "<script", " style=", "<!--"} {
			if strings.Contains(strings.ToLower(output.Text), prohibited) {
				t.Errorf("fragment contains prohibited %q", prohibited)
			}
		}
	}
	empty, err := EmitHTML(Document{}, FormatOrg, "british")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(empty.Text, "<header") || strings.Contains(empty.Text, "<h2") {
		t.Fatalf("missing metadata invented a header:\n%s", empty.Text)
	}
}

func TestRT084InlineHTMLAndNotesRemainSafeAndComplete(t *testing.T) {
	t.Parallel()
	doc := Document{Events: []Event{
		{Kind: EventCharacter, Name: "ALICE"},
		{Kind: EventDialogue, Text: `*strong* /emphasis/ +deleted+ =literal= _marked_ <& [fn:public] again [fn:public]`},
		{Kind: EventFootnote, Name: "public", Paragraphs: []string{"First <paragraph>.", "Second paragraph."}},
	}}
	output, err := EmitHTML(doc, FormatOrg, "british")
	if err != nil {
		t.Fatal(err)
	}
	w084ParseFragment(t, output.Text)
	for _, fragment := range []string{"<strong>", "<em>", "<del>", "<code>", `<mark class="folio-highlight">`, "&lt;&amp;", `id="folio-ref-1-1"`, `id="folio-ref-1-2"`, `id="folio-note-1"`, `href="#folio-ref-1-1"`, `href="#folio-ref-1-2"`} {
		if !strings.Contains(output.Text, fragment) {
			t.Errorf("missing %q in:\n%s", fragment, output.Text)
		}
	}
	if strings.Count(output.Text, `id="folio-note-1"`) != 1 || !strings.Contains(output.Text, "Second paragraph.") {
		t.Errorf("shared multi-paragraph definition incorrect:\n%s", output.Text)
	}
	markdown := Document{Events: []Event{{Kind: EventDialogue, Text: `**strong** *emphasis* ~~deleted~~ ` + "`literal`" + ` _underlined_`}}}
	markdownOutput, err := EmitHTML(markdown, FormatMarkdown, "us")
	if err != nil {
		t.Fatal(err)
	}
	w084ParseFragment(t, markdownOutput.Text)
	for _, fragment := range []string{"<strong>", "<em>", "<del>", "<code>", "<u>underlined</u>"} {
		if !strings.Contains(markdownOutput.Text, fragment) {
			t.Errorf("Markdown output missing %q in:\n%s", fragment, markdownOutput.Text)
		}
	}
	if strings.Contains(markdownOutput.Text, `<mark class="folio-highlight">`) {
		t.Errorf("Markdown underline became Org highlighting:\n%s", markdownOutput.Text)
	}

	unresolved := Document{Events: []Event{{Kind: EventDialogue, Text: "Missing [fn:absent]."}}}
	if _, err := EmitHTML(unresolved, FormatOrg, "british"); err == nil || !strings.Contains(err.Error(), "absent") {
		t.Fatalf("unresolved note returned %v", err)
	}
	recursive := Document{Events: []Event{
		{Kind: EventDialogue, Text: "Recursive [fn:a]."},
		{Kind: EventFootnote, Name: "a", Paragraphs: []string{"See [fn:b]."}},
		{Kind: EventFootnote, Name: "b", Paragraphs: []string{"See [fn:a]."}},
	}}
	if _, err := EmitHTML(recursive, FormatOrg, "british"); err == nil || !strings.Contains(strings.ToLower(err.Error()), "recurs") {
		t.Fatalf("recursive notes returned %v", err)
	}
}

func TestRT084PrivateAndReviewerMaterialIsExcluded(t *testing.T) {
	t.Parallel()
	source := `#+TITLE: Public title
* PRIVATE :noexport:
PRIVATE-NOEXPORT
* A LETTER :letter:
PRIVATE-LETTER
* ACT ONE
** Scene One
**** ALICE
Public first.[fn:review] Public second.[fn:timed] Public third.[fn:ordinary] Public fourth.[fn:near]

[fn:review] [Editor] wrote: PRIVATE-REVIEW

[fn:timed] [Editor] wrote (2026-12-09 15:00:00Z): PRIVATE-TIMED-REVIEW

[fn:ordinary] Ordinary public note.

[fn:near] [Editor] wrote PRIVATE-NEAR-MISS

[fn:unused] PRIVATE-UNUSED
`
	doc, _, err := Parse(FormatOrg, source, "combined.org")
	if err != nil {
		t.Fatal(err)
	}
	output, err := EmitHTML(doc, FormatOrg, "british")
	if err != nil {
		t.Fatal(err)
	}
	w084ParseFragment(t, output.Text)
	for _, hidden := range []string{"PRIVATE-NOEXPORT", "PRIVATE-LETTER", "PRIVATE-REVIEW", "PRIVATE-TIMED-REVIEW", "PRIVATE-UNUSED", "fn:review", "fn:timed"} {
		if strings.Contains(output.Text, hidden) {
			t.Errorf("private token %q leaked:\n%s", hidden, output.Text)
		}
	}
	for _, public := range []string{"Public first.", "Public second.", "Ordinary public note.", "PRIVATE-NEAR-MISS"} {
		if !strings.Contains(output.Text, public) {
			t.Errorf("public token %q missing:\n%s", public, output.Text)
		}
	}
}

func w084ParseFragment(t *testing.T, fragment string) []w084Element {
	t.Helper()
	decoder := xml.NewDecoder(strings.NewReader("<folio-root>" + fragment + "</folio-root>"))
	var stack []int
	var elements []w084Element
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("invalid structural fragment: %v\n%s", err, fragment)
		}
		switch current := token.(type) {
		case xml.StartElement:
			if current.Name.Local == "folio-root" {
				continue
			}
			attrs := map[string]string{}
			for _, attr := range current.Attr {
				attrs[attr.Name.Local] = attr.Value
			}
			elements = append(elements, w084Element{name: current.Name.Local, attrs: attrs})
			stack = append(stack, len(elements)-1)
		case xml.CharData:
			for _, index := range stack {
				elements[index].text += string(current)
			}
		case xml.EndElement:
			if current.Name.Local != "folio-root" && len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	if len(elements) == 0 {
		t.Fatal("fragment contains no elements")
	}
	return elements
}

func w084HasClass(elements []w084Element, class string) bool {
	for _, element := range elements {
		for _, candidate := range strings.Fields(element.attrs["class"]) {
			if candidate == class {
				return true
			}
		}
	}
	return false
}
