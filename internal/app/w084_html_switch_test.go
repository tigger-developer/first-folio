// ABOUTME: Verifies W084 retains every existing script render switch at the app boundary.
// ABOUTME: Confirms hidden cast aliases still affect capitalization before filtering.
package app

import (
	"strings"
	"testing"

	"github.com/tigger-developer/first-folio/internal/config"
	"github.com/tigger-developer/first-folio/internal/play"
)

func TestRT084HTMLRetainsRenderSwitches(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name       string
		key        string
		hidden     []string
		stillShown string
	}{
		{"stage directions", "stage-directions", []string{"STAGE-DIRECTION-TOKEN"}, "DIALOGUE-TOKEN"},
		{"frontmatter", "frontmatter", []string{"INTRO-HEADER-TOKEN", "INTRO-TEXT-TOKEN", "SCENE-INTRO-TOKEN"}, "DIALOGUE-TOKEN"},
		{"footnotes", "footnotes", []string{"PUBLIC-NOTE-TOKEN", "fn:public"}, "DIALOGUE-TOKEN"},
		{"character table", "character-table", []string{"CAST-HEADING-TOKEN", "CAST-DESCRIPTION-TOKEN"}, "ALICE enters"},
		{"transitions", "transitions", []string{"TRANSITION-TOKEN"}, "DIALOGUE-TOKEN"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := play.Document{Events: []play.Event{
				{Kind: play.EventCharacterTableStart, Text: "CAST-HEADING-TOKEN"},
				{Kind: play.EventCharacterTableRow, Name: "ALICE (Al)", Text: "CAST-DESCRIPTION-TOKEN"},
				{Kind: play.EventCharacterTableEnd},
				{Kind: play.EventIntroHeader, Text: "INTRO-HEADER-TOKEN"},
				{Kind: play.EventIntroText, Text: "INTRO-TEXT-TOKEN"},
				{Kind: play.EventActHeader, Text: "ACT"},
				{Kind: play.EventSceneHeader, Text: "SCENE"},
				{Kind: play.EventSceneIntro, Text: "SCENE-INTRO-TOKEN"},
				{Kind: play.EventStageDirection, Text: "Al enters STAGE-DIRECTION-TOKEN"},
				{Kind: play.EventCharacter, Name: "ALICE"},
				{Kind: play.EventDialogue, Text: "DIALOGUE-TOKEN [fn:public]"},
				{Kind: play.EventTransition, Text: "TRANSITION-TOKEN"},
				{Kind: play.EventFootnote, Name: "public", Paragraphs: []string{"PUBLIC-NOTE-TOKEN"}},
			}}
			dir := t.TempDir()
			cfg, err := config.Load(config.Options{Mode: config.ModeScript, Home: dir, LocalDir: dir, Source: map[string]any{"render": map[string]any{tc.key: false}}})
			if err != nil {
				t.Fatal(err)
			}
			applyScriptConfig(&doc, cfg, play.FormatHTML)
			output, err := play.EmitHTML(doc, play.FormatOrg, "british")
			if err != nil {
				t.Fatal(err)
			}
			for _, hidden := range tc.hidden {
				if strings.Contains(output.Text, hidden) {
					t.Errorf("%s leaked %q:\n%s", tc.name, hidden, output.Text)
				}
			}
			if !strings.Contains(output.Text, tc.stillShown) {
				t.Errorf("%s also hid %q:\n%s", tc.name, tc.stillShown, output.Text)
			}
		})
	}
}
