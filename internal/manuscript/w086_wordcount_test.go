// ABOUTME: Specifies W086 semantic counting, formatting and cascade behaviour.
// ABOUTME: Keeps deterministic word-count rules in the persistent Go suite.
package manuscript

import (
	"strings"
	"testing"

	"github.com/tigger-developer/first-folio/internal/source"
)

func TestRT086WordBoundariesFollowUnicodeTokenRule(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		text string
		want int
	}{
		{"empty", "", 0},
		{"ordinary", "word 123 mother-in-law abc—def “quoted”", 5},
		{"punctuation only", "— --- -- ... !? ©", 0},
		{"attached punctuation", "(hello) can’t stop...", 3},
		{"unicode whitespace", "alpha\u00a0βήτα\u2003１２３", 3},
		{"combining mark", "e\u0301lan", 1},
		{"mixed symbols", "***a*** €42 #", 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := countWordTokens(tc.text); got != tc.want {
				t.Fatalf("countWordTokens(%q) = %d, want %d", tc.text, got, tc.want)
			}
		})
	}
}

func TestRT086SemanticSelectionIncludesOnlyProseAndQuotations(t *testing.T) {
	t.Parallel()
	visible := []source.Node{
		{Type: "Str", Content: "alpha"},
		{Type: "Space"},
		{Type: "Strong", Content: []source.Node{{Type: "Str", Content: "beta"}}},
		{Type: "SoftBreak"},
		{Type: "Link", Content: []any{[]any{"", []string{}, [][]string{}}, []source.Node{{Type: "Str", Content: "gamma"}}, []string{"https://destination.invalid/hidden", ""}}},
		{Type: "LineBreak"},
		{Type: "Code", Content: []any{[]any{"", []string{}, [][]string{}}, "delta"}},
		{Type: "Note", Content: []source.Node{{Type: "Para", Content: []source.Node{{Type: "Str", Content: "hidden note"}}}}},
		{Type: "Image", Content: []any{nil, []source.Node{{Type: "Str", Content: "hidden alt"}}, []string{"image.png", "caption"}}},
	}
	nodes := []source.Node{
		{Type: "Header", Content: []any{1.0, nil, []source.Node{{Type: "Str", Content: "hidden heading"}}}},
		{Type: "Para", Content: visible},
		{Type: "BlockQuote", Content: []source.Node{{Type: "Para", Content: []source.Node{{Type: "Str", Content: "quoted words"}}}}},
		{Type: "BulletList", Content: []any{[]source.Node{{Type: "Para", Content: []source.Node{{Type: "Str", Content: "hidden list"}}}}}},
		{Type: "Table", Content: []source.Node{{Type: "Para", Content: []source.Node{{Type: "Str", Content: "hidden table"}}}}},
		{Type: "CodeBlock", Content: []any{nil, "hidden code"}},
	}
	if got := countProseNodes(nodes); got != 6 {
		t.Fatalf("semantic prose count = %d, want 6", got)
	}

	markdown := "# Hidden heading\n\nVisible prose words.\n\n> Quoted prose words.\n\n- hidden list words\n\n```\nhidden code words\n```\n"
	org := "* Hidden heading\n\nVisible prose words.\n\n#+BEGIN_QUOTE\nQuoted prose words.\n#+END_QUOTE\n\n- hidden list words\n\n#+BEGIN_SRC text\nhidden code words\n#+END_SRC\n"
	for format, text := range map[string]string{"markdown": markdown, "org": org} {
		parsed, err := source.Prose(format, text)
		if err != nil {
			t.Fatalf("source.Prose(%s): %v", format, err)
		}
		if got := countProseNodes(parsed); got != 6 {
			t.Fatalf("%s semantic prose count = %d, want 6", format, got)
		}
	}
}

func TestRT086ExampleFormats(t *testing.T) {
	t.Parallel()
	cases := []struct {
		example string
		count   int
		want    string
	}{
		{"105,001 words", 105001, "105,001 words"},
		{"105001 words", 105001, "105001 words"},
		{"105,000 words", 105499, "105,000 words"},
		{"105,000 words", 105500, "106,000 words"},
		{"105000 words", 105500, "106000 words"},
		{"105k words", 105500, "106k words"},
		{"105.000 mots", 105500, "106.000 mots"},
		{"Word count: 105,000", 104500, "Word count: 105,000"},
		{"105.001 mots", 105001, "105.001 mots"},
		{"105,000 words", 0, "0 words"},
	}
	for _, tc := range cases {
		parsed, err := parseWordCountExample(tc.example)
		if err != nil {
			t.Fatalf("parseWordCountExample(%q): %v", tc.example, err)
		}
		if got := parsed.Format(tc.count); got != tc.want {
			t.Fatalf("format %q at %d = %q, want %q", tc.example, tc.count, got, tc.want)
		}
	}
	for _, invalid := range []string{"words", "1 and 2 words", "10,00 words", "105.5k words", "-105000 words", "1e5 words", "105 000 words"} {
		if _, err := parseWordCountExample(invalid); err == nil || !strings.Contains(err.Error(), "folio.manuscript.wordcount-format") {
			t.Fatalf("invalid example %q returned %v", invalid, err)
		}
	}
}

func TestRT086AutoActivationAndLiteralCompatibility(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		source string
		local  string
		cli    string
		want   string
		auto   bool
	}{
		{"source auto", "auto", "", "", "3 words", true},
		{"mixed case source auto", " AUTO ", "", "", "3 words", true},
		{"local auto overrides source", "source literal", "auto", "", "3 words", true},
		{"CLI auto overrides source", "source literal", "", "AuTo", "3 words", true},
		{"local literal retains existing precedence", "auto", "20.000 mots", "AuTo", "20.000 mots", false},
		{"local auto retains existing precedence", "source literal", "auto", "about 90,000 words", "3 words", true},
		{"empty remains empty", "", "", "", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := Config{WordCount: tc.local}
			normalizeConfig(&cfg)
			meta := Metadata{WordCount: tc.source}
			applyMetadataOverrides(&meta, Options{WordCount: tc.cli}, cfg)
			if tc.auto && !strings.EqualFold(strings.TrimSpace(meta.WordCount), "auto") {
				t.Fatalf("cascade resolved %q, want auto", meta.WordCount)
			}
			if err := applyAutomaticWordCount("markdown", "One two three.", &meta, cfg); err != nil {
				t.Fatalf("automatic count: %v", err)
			}
			if meta.WordCount != tc.want {
				t.Fatalf("resolved word count = %q, want %q", meta.WordCount, tc.want)
			}
		})
	}

	sourceDoc := Document{Metadata: Metadata{Title: "Probe", WordCount: "auto"}}
	serialized := RenderMarkdown(sourceDoc)
	if !strings.Contains(serialized, "wordcount: \"auto\"") {
		t.Fatalf("source serialization replaced automatic metadata:\n%s", serialized)
	}

	cfg := Config{}
	normalizeConfig(&cfg)
	cfg.Folio.Manuscript.WordCountFormat = "invalid"
	for _, literal := range []string{"", "20.000 mots", "approximately 90,000 words"} {
		meta := Metadata{WordCount: literal}
		if err := applyAutomaticWordCount("markdown", "One two three.", &meta, cfg); err != nil {
			t.Fatalf("literal %q consumed unused format: %v", literal, err)
		}
		if meta.WordCount != literal {
			t.Fatalf("literal changed from %q to %q", literal, meta.WordCount)
		}
	}
}
