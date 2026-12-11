// ABOUTME: Implements the public stage-play conversion subcommand in Go.
// ABOUTME: Owns option parsing, validation, configuration, filtering, and text output.
package app

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/tigger-developer/first-folio/internal/config"
	"github.com/tigger-developer/first-folio/internal/play"
)

type convertOptions struct {
	to                string
	force             bool
	preserveFootnotes bool
	cli               map[string]any
	source            string
	target            string
	characterPDFs     string
}

func runConvert(args []string, stdout io.Writer, stderr io.Writer) error {
	opts, err := parseConvertOptions(args)
	if err != nil {
		return err
	}
	sourceFormat, err := play.FormatFromPath(opts.source)
	if err != nil {
		return err
	}
	if !sourceFormat.Readable() {
		if sourceFormat == play.FormatODT {
			return fmt.Errorf("cannot read from odt format. ODT is write-only")
		}
		if sourceFormat == play.FormatDOCX {
			return fmt.Errorf("cannot read from docx format. DOCX is write-only")
		}
		return fmt.Errorf("cannot read from %s format. PDF is write-only", sourceFormat)
	}
	var sourceConfig map[string]any
	var sourceWarnings []string
	switch sourceFormat {
	case play.FormatOrg:
		var orgPrefix string
		orgPrefix, err = readOrgConfigurationPrefix(opts.source)
		if err != nil {
			return err
		}
		sourceConfig, sourceWarnings, err = orgScriptSourceConfig(orgPrefix, opts.source)
		if err != nil {
			return err
		}
	case play.FormatMarkdown:
		sourceConfig, err = markdownScriptSourceConfig(opts.source)
		if err != nil {
			return err
		}
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("finding home directory: %w", err)
	}
	cfg, err := config.Load(config.Options{
		Mode:     config.ModeScript,
		Home:     home,
		LocalDir: filepath.Dir(opts.source),
		Source:   sourceConfig,
		CLI:      opts.cli,
	})
	if err != nil {
		return err
	}
	for _, warning := range cfg.Warnings() {
		if _, err := fmt.Fprintln(stderr, "Warning:", warning); err != nil {
			return err
		}
	}
	for _, warning := range sourceWarnings {
		if _, err := fmt.Fprintln(stderr, "Warning:", warning); err != nil {
			return err
		}
	}

	targetFormat, toStdout, err := convertTarget(opts, cfg)
	if err != nil {
		return err
	}
	if opts.characterPDFs != "" {
		if toStdout || opts.target == "" || targetFormat != play.FormatPDF || strings.HasSuffix(strings.ToLower(opts.target), ".typ") {
			return fmt.Errorf("--character-pdfs requires an explicit PDF file target")
		}
	}
	if cover, enabled, err := cfg.CoverImage(); err != nil {
		return err
	} else if enabled {
		if opts.target != "" && strings.HasSuffix(strings.ToLower(opts.target), ".typ") {
			return fmt.Errorf("folio.cover-image is not supported for standalone Typst output")
		}
		if targetFormat != play.FormatPDF && targetFormat != play.FormatDOCX {
			if cover.BackdropMode != "" {
				return fmt.Errorf("folio.cover-image.backdrop is not supported for %s conversion", targetFormat)
			}
			return fmt.Errorf("folio.cover-image is not supported for %s conversion", targetFormat)
		}
	}
	var raw []byte
	if targetFormat == play.FormatODT {
		raw, err = readODTSource(opts.source)
	} else if targetFormat == play.FormatDOCX {
		raw, err = readDOCXSource(opts.source)
	} else {
		raw, err = readTextInput(opts.source)
	}
	if err != nil {
		return err
	}
	doc, parseWarnings, err := play.Parse(sourceFormat, string(raw), opts.source)
	if err != nil {
		return err
	}
	for _, warning := range parseWarnings {
		fmt.Fprintln(stderr, warning)
	}
	castSource := play.Document{Metadata: doc.Metadata, Events: append([]play.Event(nil), doc.Events...)}
	applyScriptConfig(&doc, cfg, targetFormat)
	if targetFormat == play.FormatHTML {
		result, emitErr := play.EmitHTML(doc, sourceFormat, cfg.String("folio.style", "british"))
		if emitErr != nil {
			return fmt.Errorf("%s: %w", opts.source, emitErr)
		}
		return publishTextResult(result, opts.target, toStdout, stdout, stderr)
	}
	if targetFormat == play.FormatODT {
		return exportODT(doc, cfg, sourceFormat, opts, toStdout, stdout, stderr)
	}
	if targetFormat == play.FormatDOCX {
		return exportDOCX(doc, cfg, sourceFormat, opts, toStdout, stdout, stderr)
	}
	if targetFormat == play.FormatPDF {
		if opts.characterPDFs != "" {
			return renderCharacterPDFBatch(doc, castSource, cfg, sourceFormat, opts.source, opts.target, opts.characterPDFs, stderr)
		}
		return renderPlayDocumentForSource(doc, cfg, sourceFormat, opts.source, opts.target, toStdout, opts.force, stdout, stderr)
	}
	result, err := play.Emit(doc, targetFormat)
	if err != nil {
		return err
	}
	return publishTextResult(result, opts.target, toStdout, stdout, stderr)
}

func publishTextResult(result play.Output, target string, toStdout bool, stdout, stderr io.Writer) error {
	for _, warning := range result.Warnings {
		if _, err := fmt.Fprintln(stderr, warning); err != nil {
			return err
		}
	}
	if toStdout {
		_, err := io.WriteString(stdout, result.Text)
		return err
	}
	dir := filepath.Dir(target)
	staging, err := os.CreateTemp(dir, ".folio-text-*")
	if err != nil {
		return fmt.Errorf("creating staging file beside %s: %w", target, err)
	}
	name := staging.Name()
	defer os.Remove(name)
	if _, err = io.WriteString(staging, result.Text); err != nil {
		_ = staging.Close()
		return fmt.Errorf("writing staging file for %s: %w", target, err)
	}
	if err = staging.Sync(); err != nil {
		_ = staging.Close()
		return fmt.Errorf("syncing staging file for %s: %w", target, err)
	}
	if err = staging.Chmod(0o644); err != nil {
		_ = staging.Close()
		return fmt.Errorf("setting staging permissions for %s: %w", target, err)
	}
	if err = staging.Close(); err != nil {
		return fmt.Errorf("closing staging file for %s: %w", target, err)
	}
	if err = os.Rename(name, target); err != nil {
		return fmt.Errorf("publishing %s: %w", target, err)
	}
	return nil
}

func parseConvertOptions(args []string) (convertOptions, error) {
	opts := convertOptions{cli: map[string]any{}}
	var positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--force":
			opts.force = true
		case "--preserve-footnotes":
			opts.preserveFootnotes = true
		case "--character-pdfs":
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "--") {
				return opts, fmt.Errorf("missing value for --character-pdfs")
			}
			i++
			opts.characterPDFs = args[i]
			if opts.characterPDFs == "" {
				return opts, fmt.Errorf("missing value for --character-pdfs")
			}
		case "--direction-italic":
			opts.cli["direction-italic"] = true
		case "--no-direction-italic":
			opts.cli["direction-italic"] = false
		case "--direction-center", "--direction-centre":
			opts.cli["direction-center"] = true
		case "--no-direction-center", "--no-direction-centre":
			opts.cli["direction-center"] = false
		default:
			if strings.HasPrefix(arg, "--") {
				key, value, consumed, err := optionValue(args, i)
				if err != nil {
					return opts, err
				}
				i += consumed
				if key == "to" {
					opts.to = value
				} else if key == "character-pdfs" {
					if value == "" {
						return opts, fmt.Errorf("missing value for --character-pdfs")
					}
					opts.characterPDFs = value
				} else {
					opts.cli[key] = value
				}
			} else {
				positional = append(positional, arg)
			}
		}
	}
	if len(positional) == 0 {
		return opts, fmt.Errorf("no source file specified\nUsage: folio convert <source> [target] [--to FORMAT]")
	}
	if len(positional) > 2 {
		return opts, fmt.Errorf("too many positional arguments")
	}
	opts.source = config.ExpandPath(positional[0])
	opts.characterPDFs = config.ExpandPath(opts.characterPDFs)
	if len(positional) == 2 {
		opts.target = config.ExpandPath(positional[1])
	}
	return opts, nil
}

func optionValue(args []string, index int) (string, string, int, error) {
	arg := strings.TrimPrefix(args[index], "--")
	if key, value, ok := strings.Cut(arg, "="); ok {
		return key, value, 0, nil
	}
	if index+1 >= len(args) || strings.HasPrefix(args[index+1], "--") {
		return "", "", 0, fmt.Errorf("missing value for --%s", arg)
	}
	return arg, args[index+1], 1, nil
}

func readTextInput(path string) ([]byte, error) {
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, fmt.Errorf("file not found: %s", path)
	}
	if err != nil {
		return nil, fmt.Errorf("cannot open %s: %w", path, err)
	}
	probe := raw
	if len(probe) > 8192 {
		probe = probe[:8192]
	}
	if strings.IndexByte(string(probe), 0) >= 0 {
		return nil, fmt.Errorf("%s appears to be a binary file, not a text document", path)
	}
	if !utf8.Valid(raw) {
		return nil, fmt.Errorf("%s has invalid encoding: expected UTF-8", path)
	}
	return raw, nil
}

func convertTarget(opts convertOptions, cfg config.Config) (play.Format, bool, error) {
	if opts.target != "" {
		format, err := play.FormatFromPath(opts.target)
		return format, false, err
	}
	name := opts.to
	if name == "" {
		name = cfg.String("folio.default-format", "")
		if name == "" {
			return "", false, fmt.Errorf("no target file or --to format specified, and no default-format configured")
		}
	}
	format, err := play.ParseFormat(name)
	return format, true, err
}

func applyScriptConfig(doc *play.Document, cfg config.Config, targetFormat play.Format) {
	play.CapitalizeStageNames(doc)
	for _, key := range []string{"title", "subtitle", "author", "date", "version"} {
		if value := cfg.String(key, ""); value != "" {
			doc.Metadata[key] = value
		}
	}
	showFootnotes := cfg.Bool("render.footnotes", true)
	knownFootnotes := map[string]bool{}
	if !showFootnotes {
		for _, event := range doc.Events {
			if event.Kind == play.EventFootnote {
				knownFootnotes[event.Name] = true
			}
		}
	}
	filtered := doc.Events[:0]
	for _, event := range doc.Events {
		keep := true
		switch event.Kind {
		case play.EventStageDirection:
			keep = cfg.Bool("render.stage-directions", true)
		case play.EventCharacterTableStart, play.EventCharacterTableRow, play.EventCharacterTableEnd:
			keep = cfg.Bool("render.character-table", true)
		case play.EventFootnote:
			keep = showFootnotes
		case play.EventTransition:
			keep = cfg.Bool("render.transitions", true)
		case play.EventIntroHeader, play.EventIntroText:
			keep = cfg.Bool("render.frontmatter", true)
		case play.EventSceneIntro:
			if targetFormat == play.FormatPDF || targetFormat == play.FormatDOCX || targetFormat == play.FormatODT || targetFormat == play.FormatHTML {
				keep = cfg.Bool("render.frontmatter", true)
			}
		}
		if keep {
			if !showFootnotes {
				event.Text = stripFootnoteReferences(event.Text, knownFootnotes)
				event.Direction = stripFootnoteReferences(event.Direction, knownFootnotes)
				event.Name = stripFootnoteReferences(event.Name, knownFootnotes)
			}
			filtered = append(filtered, event)
		}
	}
	doc.Events = filtered
}

func stripFootnoteReferences(text string, known map[string]bool) string {
	if len(known) == 0 || !strings.Contains(text, "[") {
		return text
	}
	var result strings.Builder
	start := 0
	for i := 0; i < len(text); i++ {
		if text[i] != '[' {
			continue
		}
		labelStart := i + 1
		if strings.HasPrefix(text[labelStart:], "fn:") {
			labelStart += 3
		} else if strings.HasPrefix(text[labelStart:], "^") {
			labelStart++
		} else {
			continue
		}
		close := strings.IndexByte(text[labelStart:], ']')
		if close < 0 || !known[text[labelStart:labelStart+close]] {
			continue
		}
		backslashes := 0
		for j := i - 1; j >= 0 && text[j] == '\\'; j-- {
			backslashes++
		}
		if backslashes%2 != 0 {
			continue
		}
		result.WriteString(text[start:i])
		i = labelStart + close
		start = i + 1
	}
	if start == 0 {
		return text
	}
	result.WriteString(text[start:])
	return result.String()
}
