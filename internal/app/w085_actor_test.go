// ABOUTME: Specifies W085 rendering, output planning and compatibility boundaries.
// ABOUTME: Keeps actor metadata separate from ordinary script metadata.
package app

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tigger-developer/first-folio/internal/config"
	"github.com/tigger-developer/first-folio/internal/play"
)

func TestRT085_1ActorTypstUsesSharedHighlight(t *testing.T) {
	doc := play.Document{Events: []play.Event{
		{Kind: play.EventCharacterTableRow, Name: "ALICE"},
		{Kind: play.EventCharacterTableRow, Name: "BOB"},
		{Kind: play.EventCharacterTableRow, Name: "NIGEL"},
		{Kind: play.EventCharacterTableRow, Name: "DORA"},
		{Kind: play.EventCharacter, Name: "ALICE", Direction: "quietly"},
		{Kind: play.EventDialogue, Text: "ALICE-LINE"},
		{Kind: play.EventCharacter, Name: "BOB"},
		{Kind: play.EventDialogue, Text: "BOB-LINE"},
		{Kind: play.EventCharacter, Name: "ALICE, BOB and NIGEL", Direction: "together"},
		{Kind: play.EventDialogue, Text: "THREE-LINE"},
		{Kind: play.EventCharacter, Name: "ALL"},
		{Kind: play.EventDialogue, Text: "ALL-LINE"},
		{Kind: play.EventCharacter, Name: "EVE"},
		{Kind: play.EventDialogue, Text: "EVE-LINE"},
		{Kind: play.EventStageDirection, Text: "DORA crosses DORA-DIRECTION."},
	}}
	plans, err := play.BuildActorPlans(doc)
	if err != nil {
		t.Fatal(err)
	}
	cfg := w085Config(t, nil)
	for _, plan := range plans {
		typst, renderErr := renderPlayTypstForActor(doc, cfg, play.FormatOrg, actorProjection{Primary: plan.Primary, Plan: &plan})
		if renderErr != nil {
			t.Fatal(renderErr)
		}
		for _, marker := range []string{"ALICE-LINE", "BOB-LINE", "THREE-LINE", "ALL-LINE", "EVE-LINE", "DORA-DIRECTION"} {
			if !strings.Contains(typst, marker) {
				t.Errorf("%s copy lost %s", plan.Primary, marker)
			}
		}
		if !strings.Contains(typst, `rgb("#FFF59D")`) || !strings.Contains(typst, `#highlight(fill: rgb("#FFF59D"))[#dialogue("ALL")`) {
			t.Errorf("incomplete or unhighlighted %s source", plan.Primary)
		}
		if plan.Primary == "NIGEL" && !strings.Contains(typst, `#highlight(fill: rgb("#FFF59D"))[#dialogue("ALICE, BOB and NIGEL"`) {
			t.Error("Nigel three-person speech is not highlighted")
		}
		if plan.Primary == "DORA" && !strings.Contains(typst, `#highlight(fill: rgb("#FFF59D"))[#stage-direction[DORA crosses DORA-DIRECTION.`) {
			t.Error("Dora named direction is not highlighted")
		}
		if plan.Primary == "EVE" && !strings.Contains(typst, `#highlight(fill: rgb("#FFF59D"))[#dialogue("EVE")`) {
			t.Error("undeclared Eve speech is not highlighted")
		}
	}
}

func TestRT085_2SelectedDirectionsUseWholeBlockHighlight(t *testing.T) {
	doc := play.Document{Events: []play.Event{
		{Kind: play.EventCharacterTableRow, Name: "ALICE (ALLY)"},
		{Kind: play.EventCharacterTableRow, Name: "BOB"},
		{Kind: play.EventStageDirection, Text: "Ally enters DIRECTION-ALLY."},
		{Kind: play.EventStageDirection, Text: "A SMALL sound DIRECTION-SMALL."},
		{Kind: play.EventStageDirection, Text: "EVERYONE turns DIRECTION-EVERYONE."},
	}}
	plans, err := play.BuildActorPlans(doc)
	if err != nil {
		t.Fatal(err)
	}
	for _, plan := range plans {
		typst, renderErr := renderPlayTypstForActor(doc, w085Config(t, nil), play.FormatOrg, actorProjection{Primary: plan.Primary, Plan: &plan})
		if renderErr != nil {
			t.Fatal(renderErr)
		}
		if !strings.Contains(typst, `#highlight(fill: rgb("#FFF59D"))[#stage-direction[`) || !strings.Contains(typst, "DIRECTION-EVERYONE") {
			t.Errorf("%s lacks whole-block collective highlight", plan.Primary)
		}
		if plan.Primary == "ALICE" && !strings.Contains(typst, `#highlight(fill: rgb("#FFF59D"))[#stage-direction[Ally enters DIRECTION-ALLY.`) {
			t.Error("Alice alias direction missing")
		}
		if strings.Contains(typst, `#highlight(fill: rgb("#FFF59D"))[#stage-direction[A SMALL sound DIRECTION-SMALL.`) {
			t.Error("SMALL falsely matched ALL")
		}
	}
}

func TestRT085_3BatchPlanningValidatesDirectoryAndFilenames(t *testing.T) {
	actors := []play.ActorPlan{{Primary: "ÁINE O'NEILL"}, {Primary: "BOB"}}
	for _, existing := range []bool{false, true} {
		dir := filepath.Join(t.TempDir(), "actor copies")
		if existing {
			if err := os.Mkdir(dir, 0o755); err != nil {
				t.Fatal(err)
			}
		}
		outputs, err := planActorOutputs(dir, filepath.Join(t.TempDir(), "play.pdf"), actors, true)
		if err != nil {
			t.Fatal(err)
		}
		if len(outputs) != 2 || filepath.Base(outputs[0].Path) != "play-aine-oneill.pdf" || filepath.Base(outputs[1].Path) != "play-bob.pdf" {
			t.Fatalf("outputs=%v", outputs)
		}
		if info, statErr := os.Stat(dir); statErr != nil || !info.IsDir() {
			t.Fatalf("directory not created: %v", statErr)
		}
	}
	for _, tc := range []struct {
		name   string
		actors []play.ActorPlan
		setup  func(string) error
	}{
		{"file root", actors, func(path string) error { return os.WriteFile(path, []byte("x"), 0o600) }},
		{"empty slug", []play.ActorPlan{{Primary: "!!!"}}, nil},
		{"collision", []play.ActorPlan{{Primary: "Alice"}, {Primary: "ALICE"}}, nil},
		{"symlink root", actors, func(path string) error { return os.Symlink(t.TempDir(), path) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "copies")
			if tc.setup != nil {
				if err := tc.setup(dir); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := planActorOutputs(dir, filepath.Join(t.TempDir(), "play.pdf"), tc.actors, true); err == nil {
				t.Fatal("invalid plan accepted")
			}
			if tc.setup == nil {
				if _, err := os.Stat(dir); !os.IsNotExist(err) {
					t.Errorf("invalid plan created root: %v", err)
				}
			}
		})
	}
	for _, kind := range []string{"directory", "symlink"} {
		t.Run("actor target "+kind, func(t *testing.T) {
			root := t.TempDir()
			target := filepath.Join(root, "play.pdf")
			actorPath := filepath.Join(root, "play-bob.pdf")
			var err error
			if kind == "directory" {
				err = os.Mkdir(actorPath, 0o755)
			} else {
				err = os.Symlink(target, actorPath)
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err = planActorOutputs(root, target, []play.ActorPlan{{Primary: "BOB"}}, false); err == nil || !strings.Contains(err.Error(), actorPath) {
				t.Fatalf("unsafe actor target error=%v", err)
			}
		})
	}
}

func TestRT085_4UnsupportedFormsRemainBounded(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "play.org")
	if err := os.WriteFile(source, []byte("* ACT\n** Scene\n**** ALICE\nLine.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"convert", source, "--to", "pdf", "--character-pdfs", filepath.Join(dir, "stdout")},
		{"convert", source, filepath.Join(dir, "play.typ"), "--character-pdfs", filepath.Join(dir, "typst")},
		{"convert", source, filepath.Join(dir, "play.docx"), "--character-pdfs", filepath.Join(dir, "docx")},
		{"convert", source, filepath.Join(dir, "play.odt"), "--character-pdfs", filepath.Join(dir, "odt")},
	} {
		var stdout, stderr bytes.Buffer
		status := Run(args, strings.NewReader(""), &stdout, &stderr)
		if status == 0 || !strings.Contains(stderr.String(), "--character-pdfs") {
			t.Errorf("args=%v status=%d stderr=%q", args, status, stderr.String())
		}
		if _, err := os.Stat(args[len(args)-1]); !os.IsNotExist(err) {
			t.Errorf("unsupported form created directory: %v", err)
		}
	}
	for _, tc := range []struct{ extension, source string }{
		{"org", "* ACT\n** Scene\n**** ALICE\nORG-MARKER\n"},
		{"md", "# ACT\n## Scene\n**ALICE:**\nMARKDOWN-MARKER\n"},
		{"fountain", "Title: Test\n\nINT. ROOM - DAY\n\nALICE\nFOUNTAIN-MARKER\n"},
	} {
		path := filepath.Join(dir, "plain."+tc.extension)
		target := filepath.Join(dir, "plain-"+tc.extension+".typ")
		if err := os.WriteFile(path, []byte(tc.source), 0o600); err != nil {
			t.Fatal(err)
		}
		var stdout, stderr bytes.Buffer
		if status := Run([]string{"convert", path, target}, strings.NewReader(""), &stdout, &stderr); status != 0 {
			t.Errorf("unchanged %s conversion failed: %s", tc.extension, stderr.String())
		}
	}
	var stdout, stderr bytes.Buffer
	status := Run([]string{"convert", source, filepath.Join(dir, "supported.pdf"), "--character-pdfs", filepath.Join(dir, "supported")}, strings.NewReader(""), &stdout, &stderr)
	if status != 0 {
		t.Errorf("supported PDF form rejected: status=%d stderr=%q", status, stderr.String())
	}
	if entries, err := os.ReadDir(filepath.Join(dir, "supported")); err != nil || len(entries) != 1 {
		t.Errorf("supported PDF form actor files=%v error=%v", entries, err)
	}
	stdout.Reset()
	stderr.Reset()
	equalsDir := filepath.Join(dir, "supported-equals")
	status = Run([]string{"convert", source, filepath.Join(dir, "supported-equals.pdf"), "--character-pdfs=" + equalsDir}, strings.NewReader(""), &stdout, &stderr)
	if status != 0 {
		t.Errorf("supported equals PDF form rejected: status=%d stderr=%q", status, stderr.String())
	}
	if entries, err := os.ReadDir(equalsDir); err != nil || len(entries) != 1 {
		t.Errorf("supported equals PDF form actor files=%v error=%v", entries, err)
	}
	for _, args := range [][]string{
		{"convert", source, filepath.Join(dir, "empty-separated.pdf"), "--character-pdfs", ""},
		{"convert", source, filepath.Join(dir, "empty-equals.pdf"), "--character-pdfs="},
	} {
		stdout.Reset()
		stderr.Reset()
		if status = Run(args, strings.NewReader(""), &stdout, &stderr); status == 0 || !strings.Contains(stderr.String(), "missing value for --character-pdfs") {
			t.Errorf("empty character PDF directory args=%v status=%d stderr=%q", args, status, stderr.String())
		}
	}
}

func TestRT085_5ActorDisplayAndRunningMetadata(t *testing.T) {
	for _, tc := range []struct{ title, subtitle, wantSubtitle string }{
		{"Original", "Subtitle", "Original: Subtitle"},
		{"Original", "", "Original"},
		{"", "Subtitle", "Subtitle"},
		{"", "", ""},
	} {
		for _, titlePage := range []bool{true, false} {
			doc := play.Document{Metadata: map[string]string{"title": tc.title, "subtitle": tc.subtitle}, Events: []play.Event{{Kind: play.EventCharacter, Name: "ALICE"}, {Kind: play.EventDialogue, Text: "Line"}}}
			cfg := w085Config(t, map[string]any{"folio": map[string]any{"title-page": map[string]any{"enabled": titlePage}, "page-header": map[string]any{"enabled": true, "format": "[title] | [character]"}}})
			typst, err := renderPlayTypstForActor(doc, cfg, play.FormatOrg, actorProjection{Primary: "ALICE", Plan: &play.ActorPlan{Primary: "ALICE", Selected: map[int]bool{0: true, 1: true}}})
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(typst, "ALICE") || !strings.Contains(typst, tc.wantSubtitle) || !strings.Contains(typst, tc.title+" | ALICE") {
				t.Errorf("projection title=%q subtitle=%q titlePage=%v\n%s", tc.title, tc.subtitle, titlePage, typst)
			}
			ordinary, err := renderPlayTypst(doc, cfg, play.FormatOrg)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(ordinary, tc.title+" | ALICE") || strings.Contains(ordinary, "Original: Subtitle") {
				t.Errorf("ordinary projection acquired actor metadata:\n%s", ordinary)
			}
		}
	}
}

func w085Config(t *testing.T, source map[string]any) config.Config {
	t.Helper()
	dir := t.TempDir()
	cfg, err := config.Load(config.Options{Mode: config.ModeScript, Home: dir, LocalDir: dir, Source: source})
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}
