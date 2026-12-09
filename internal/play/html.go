// ABOUTME: Emits a safe semantic HTML fragment from the typed stage-play model.
// ABOUTME: Preserves source-aware inline meaning and reachable public footnotes.
package play

import (
	"fmt"
	"html"
	"regexp"
	"strings"

	"github.com/tigger-developer/first-folio/internal/source"
)

var (
	htmlNoteReferenceRE = regexp.MustCompile(`\[(?:fn:|\^)([^\]]+)\]`)
	reviewerNoteRE      = regexp.MustCompile(`^\[[^\]\r\n]+\] wrote(?: \(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}Z\))?:[ \t]+\S`)
)

type htmlWriter struct {
	format      Format
	notes       map[string][]string
	private     map[string]bool
	noteNumbers map[string]int
	noteOrder   []string
	references  map[string][]string
	noteStack   map[string]bool
	builder     strings.Builder
}

// EmitHTML returns one embeddable fragment rather than a document shell.
func EmitHTML(doc Document, format Format, style string) (Output, error) {
	w := htmlWriter{
		format: format, notes: map[string][]string{}, private: map[string]bool{},
		noteNumbers: map[string]int{}, references: map[string][]string{}, noteStack: map[string]bool{},
	}
	for _, event := range doc.Events {
		if event.Kind != EventFootnote {
			continue
		}
		paragraphs := eventParagraphs(event)
		w.notes[event.Name] = paragraphs
		if len(paragraphs) > 0 && reviewerNoteRE.MatchString(strings.TrimSpace(paragraphs[0])) {
			w.private[event.Name] = true
		}
	}
	style = strings.ToLower(strings.TrimSpace(style))
	if style == "" {
		style = "british"
	}
	w.builder.WriteString(`<article class="folio-script" data-folio-html="1" data-style="`)
	w.builder.WriteString(html.EscapeString(style))
	w.builder.WriteString(`">`)
	if err := w.metadata(doc.Metadata); err != nil {
		return Output{}, err
	}
	if err := w.events(doc.Events, style); err != nil {
		return Output{}, err
	}
	if err := w.noteSection(); err != nil {
		return Output{}, err
	}
	w.builder.WriteString("</article>\n")
	return Output{Text: w.builder.String()}, nil
}

func (w *htmlWriter) metadata(metadata map[string]string) error {
	hasMetadata := false
	for _, key := range []string{"title", "subtitle", "author", "date", "version"} {
		if strings.TrimSpace(metadata[key]) != "" {
			hasMetadata = true
			break
		}
	}
	if !hasMetadata {
		return nil
	}
	w.builder.WriteString(`<header class="folio-metadata">`)
	if title := metadata["title"]; title != "" {
		w.builder.WriteString(`<h2 class="folio-title">`)
		w.builder.WriteString(html.EscapeString(title))
		w.builder.WriteString(`</h2>`)
	}
	for _, item := range []struct{ key, class string }{{"subtitle", "folio-subtitle"}, {"author", "folio-author"}, {"date", "folio-date"}, {"version", "folio-version"}} {
		if value := metadata[item.key]; value != "" {
			w.builder.WriteString(`<p class="` + item.class + `">`)
			w.builder.WriteString(html.EscapeString(value))
			w.builder.WriteString(`</p>`)
		}
	}
	w.builder.WriteString(`</header>`)
	return nil
}

func (w *htmlWriter) events(events []Event, style string) error {
	var cast, intro, act, scene, speech, dialogue bool
	closeDialogue := func() {
		if dialogue {
			w.builder.WriteString(`</p>`)
			dialogue = false
		}
	}
	closeSpeech := func() {
		closeDialogue()
		if speech {
			w.builder.WriteString(`</div>`)
			speech = false
		}
	}
	closeScene := func() {
		closeSpeech()
		if scene {
			w.builder.WriteString(`</section>`)
			scene = false
		}
	}
	closeAct := func() {
		closeScene()
		if act {
			w.builder.WriteString(`</section>`)
			act = false
		}
	}
	closeIntro := func() {
		closeSpeech()
		if intro {
			w.builder.WriteString(`</section>`)
			intro = false
		}
	}
	for _, event := range events {
		switch event.Kind {
		case EventFrontMatter, EventFootnote:
			continue
		case EventCharacterTableStart:
			closeIntro()
			closeAct()
			if cast {
				w.builder.WriteString(`</dl></section>`)
			}
			cast = true
			w.builder.WriteString(`<section class="folio-cast"><h3>` + html.EscapeString(defaultText(event.Text, "Characters")) + `</h3><dl>`)
		case EventCharacterTableRow:
			if err := w.inlineElement("dt", "folio-character", event.Name); err != nil {
				return fmt.Errorf("cast character %q: %w", event.Name, err)
			}
			if err := w.inlineElement("dd", "folio-character-description", event.Text); err != nil {
				return fmt.Errorf("cast description for %q: %w", event.Name, err)
			}
		case EventCharacterTableEnd:
			if cast {
				w.builder.WriteString(`</dl></section>`)
				cast = false
			}
		case EventIntroHeader:
			if cast {
				w.builder.WriteString(`</dl></section>`)
				cast = false
			}
			closeAct()
			closeIntro()
			intro = true
			w.builder.WriteString(`<section class="folio-intro"><h3>` + html.EscapeString(event.Text) + `</h3>`)
		case EventIntroText:
			if !intro {
				intro = true
				w.builder.WriteString(`<section class="folio-intro">`)
			}
			if err := w.inlineElement("p", "folio-intro-text", event.Text); err != nil {
				return fmt.Errorf("introduction: %w", err)
			}
		case EventActHeader:
			if cast {
				w.builder.WriteString(`</dl></section>`)
				cast = false
			}
			closeIntro()
			closeAct()
			act = true
			w.builder.WriteString(`<section class="folio-act"><h3>` + html.EscapeString(event.Text) + `</h3>`)
		case EventSceneHeader:
			closeIntro()
			closeScene()
			scene = true
			w.builder.WriteString(`<section class="folio-scene"><h4>` + html.EscapeString(event.Text) + `</h4>`)
		case EventSceneIntro:
			closeSpeech()
			if err := w.inlineElement("p", "folio-scene-intro", event.Text); err != nil {
				return fmt.Errorf("scene introduction: %w", err)
			}
		case EventStageDirection:
			closeSpeech()
			class := "folio-direction"
			if style == "screenplay" {
				class = "folio-action"
			}
			if err := w.inlineElement("p", class, event.Text); err != nil {
				return fmt.Errorf("stage direction: %w", err)
			}
		case EventCharacter:
			closeSpeech()
			speech = true
			w.builder.WriteString(`<div class="folio-speech"><p class="folio-cue"><span class="folio-speaker">`)
			if err := w.inline(event.Name); err != nil {
				return fmt.Errorf("character cue %q: %w", event.Name, err)
			}
			w.builder.WriteString(`</span>`)
			if direction := strings.TrimSpace(event.Direction); direction != "" {
				direction = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(direction, "("), ")"))
				w.builder.WriteString(` <span class="folio-parenthetical">(`)
				if err := w.inline(direction); err != nil {
					return fmt.Errorf("parenthetical for %q: %w", event.Name, err)
				}
				w.builder.WriteString(`)</span>`)
			}
			w.builder.WriteString(`</p>`)
		case EventDialogue:
			if !dialogue {
				w.builder.WriteString(`<p class="folio-dialogue">`)
				dialogue = true
			} else {
				w.builder.WriteString(`<br/>`)
			}
			if err := w.inline(event.Text); err != nil {
				return fmt.Errorf("dialogue: %w", err)
			}
		case EventPropText:
			closeSpeech()
			if err := w.inlineElement("p", "folio-prop", event.Text); err != nil {
				return fmt.Errorf("prop: %w", err)
			}
		case EventTransition:
			closeSpeech()
			if err := w.inlineElement("p", "folio-transition", event.Text); err != nil {
				return fmt.Errorf("transition: %w", err)
			}
		}
	}
	closeSpeech()
	closeIntro()
	closeAct()
	if cast {
		w.builder.WriteString(`</dl></section>`)
	}
	return nil
}

func (w *htmlWriter) inlineElement(tag, class, text string) error {
	w.builder.WriteString(`<` + tag + ` class="` + class + `">`)
	if err := w.inline(text); err != nil {
		return err
	}
	w.builder.WriteString(`</` + tag + `>`)
	return nil
}

func (w *htmlWriter) inline(text string) error {
	for _, match := range htmlNoteReferenceRE.FindAllStringSubmatch(text, -1) {
		name := match[1]
		if _, ok := w.notes[name]; !ok {
			return fmt.Errorf("unknown footnote %q", name)
		}
	}
	for name := range w.private {
		text = strings.ReplaceAll(text, "[fn:"+name+"]", "")
		text = strings.ReplaceAll(text, "[^"+name+"]", "")
	}
	lines := strings.Split(text, "\n")
	for index, line := range lines {
		if index > 0 {
			w.builder.WriteString(`<br/>`)
		}
		nodes, err := source.ScriptInline(string(w.format), line, w.notes)
		if err != nil {
			return err
		}
		if err := w.nodes(nodes); err != nil {
			return err
		}
	}
	return nil
}

func (w *htmlWriter) nodes(nodes []source.Node) error {
	for _, node := range nodes {
		switch node.Type {
		case "Str":
			w.builder.WriteString(html.EscapeString(node.Content.(string)))
		case "LineBreak":
			w.builder.WriteString(`<br/>`)
		case "Code":
			content := node.Content.([]any)
			w.builder.WriteString(`<code>` + html.EscapeString(content[1].(string)) + `</code>`)
		case "Emph", "Strong", "Strikeout", "Underline":
			tag, class := map[string]string{"Emph": "em", "Strong": "strong", "Strikeout": "del", "Underline": "u"}[node.Type], ""
			if node.Type == "Underline" && w.format == FormatOrg {
				tag, class = "mark", ` class="folio-highlight"`
			}
			w.builder.WriteString("<" + tag + class + ">")
			if err := w.nodes(node.Content.([]source.Node)); err != nil {
				return err
			}
			w.builder.WriteString("</" + tag + ">")
		case "Link":
			content := node.Content.([]any)
			target := content[2].([]string)[0]
			w.builder.WriteString(`<a href="` + html.EscapeString(target) + `">`)
			if err := w.nodes(content[1].([]source.Node)); err != nil {
				return err
			}
			w.builder.WriteString(`</a>`)
		case "NoteReference":
			name := node.Content.(string)
			if w.private[name] {
				continue
			}
			if w.noteStack[name] {
				return fmt.Errorf("recursive footnote %q", name)
			}
			number := w.noteNumbers[name]
			if number == 0 {
				number = len(w.noteOrder) + 1
				w.noteNumbers[name] = number
				w.noteOrder = append(w.noteOrder, name)
			}
			occurrence := len(w.references[name]) + 1
			id := fmt.Sprintf("folio-ref-%d-%d", number, occurrence)
			w.references[name] = append(w.references[name], id)
			w.builder.WriteString(fmt.Sprintf(`<sup class="folio-note-ref"><a id="%s" href="#folio-note-%d">%d</a></sup>`, id, number, number))
		}
	}
	return nil
}

func (w *htmlWriter) noteSection() error {
	if len(w.noteOrder) == 0 {
		return nil
	}
	w.builder.WriteString(`<section class="folio-notes"><h3>Notes</h3><ol>`)
	if err := w.validateNoteGraph(); err != nil {
		return err
	}
	for index := 0; index < len(w.noteOrder); index++ {
		name := w.noteOrder[index]
		number := w.noteNumbers[name]
		if w.noteStack[name] {
			return fmt.Errorf("recursive footnote %q", name)
		}
		w.noteStack[name] = true
		w.builder.WriteString(fmt.Sprintf(`<li id="folio-note-%d">`, number))
		for _, paragraph := range w.notes[name] {
			if err := w.inlineElement("p", "folio-note-text", paragraph); err != nil {
				delete(w.noteStack, name)
				return fmt.Errorf("footnote %q: %w", name, err)
			}
		}
		for _, reference := range w.references[name] {
			w.builder.WriteString(`<a class="folio-note-backref" href="#` + reference + `">↩</a>`)
		}
		w.builder.WriteString(`</li>`)
		delete(w.noteStack, name)
	}
	w.builder.WriteString(`</ol></section>`)
	return nil
}

func (w *htmlWriter) validateNoteGraph() error {
	visited := map[string]bool{}
	active := map[string]bool{}
	var visit func(string) error
	visit = func(name string) error {
		if active[name] {
			return fmt.Errorf("recursive footnote %q", name)
		}
		if visited[name] || w.private[name] {
			return nil
		}
		active[name] = true
		for _, paragraph := range w.notes[name] {
			for _, match := range htmlNoteReferenceRE.FindAllStringSubmatch(paragraph, -1) {
				child := match[1]
				if _, ok := w.notes[child]; !ok {
					return fmt.Errorf("footnote %q references unknown footnote %q", name, child)
				}
				if err := visit(child); err != nil {
					return err
				}
			}
		}
		delete(active, name)
		visited[name] = true
		return nil
	}
	for _, name := range w.noteOrder {
		if err := visit(name); err != nil {
			return err
		}
	}
	return nil
}
