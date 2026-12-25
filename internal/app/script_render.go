// ABOUTME: Renders typed stage-play events through the file-backed Typst template.
// ABOUTME: Validates layout literals, escapes content contexts, and invokes Typst directly.
package app

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"text/template"

	folio "github.com/tigger-developer/first-folio"
	"github.com/tigger-developer/first-folio/internal/config"
	"github.com/tigger-developer/first-folio/internal/play"
	"github.com/tigger-developer/first-folio/internal/source"
	typstutil "github.com/tigger-developer/first-folio/internal/typst"
)

var (
	dimensionRE = regexp.MustCompile(`^(?:0|-?(?:\d+(?:\.\d+)?)(?:pt|mm|cm|in|em|%))$`)
	alignRE     = regexp.MustCompile(`^(?:left|center|right)$`)
	pageRE      = regexp.MustCompile(`^[A-Za-z0-9-]+$`)

	boldItalicRE = regexp.MustCompile(`\*\*\*([^*\n]+)\*\*\*`)
	boldRE       = regexp.MustCompile(`\*\*([^*\n]+)\*\*`)
	codeTickRE   = regexp.MustCompile("`([^`\\n]+)`")
	codeOrgRE    = regexp.MustCompile(`=([^=\n]+)=`)
	orgItalicRE  = regexp.MustCompile(`/([^/\n]+?)/`)
	underlineRE  = regexp.MustCompile(`_([^_\n]+)_`)
	orgStrikeRE  = regexp.MustCompile(`\+([^+\n]+)\+`)
	mdStrikeRE   = regexp.MustCompile(`~~([^~\n]+)~~`)
	starPairRE   = regexp.MustCompile(`\*([^*\n]+)\*`)
)

type scriptRunningMatter struct {
	Enabled                                      bool
	Font                                         typstFontData
	Format                                       string
	Align, DistanceFromEdge, ContentPaddingAfter string
}

type scriptCoverData struct {
	Mode, Placement, BackdropMode        string
	ImagePath, BlurredPath, BackdropPath string
	Width, Height, PageWidth, PageHeight string
	WashFill, TextFill                   string
	BackdropFill, BackdropWashFill       string
	BackdropTextFill                     string
	TitlePadding, FooterPadding          string
	DodgeFactor, DodgePadding            string
	HasUpper, HasLower, HasBlur          bool
}

var scriptRunningTokenRE = regexp.MustCompile(`\[([^\[\]]+)\]`)

func scriptRunningAlign(value string) (string, error) {
	parts := strings.Split(strings.TrimSpace(value), "-")
	if len(parts) == 1 && alignRE.MatchString(parts[0]) {
		return parts[0], nil
	}
	if len(parts) == 2 && alignRE.MatchString(parts[0]) && alignRE.MatchString(parts[1]) {
		return "if calc.odd(pg) { " + parts[1] + " } else { " + parts[0] + " }", nil
	}
	return "", fmt.Errorf("invalid running matter alignment %q", value)
}

func scriptRunningFormats(doc play.Document, cfg config.Config, path, fallback, character string) string {
	body := cfg.String(path+".format", fallback)
	alt := cfg.String(path+".alt-format", "")
	facing := func(base, alternate string, hasAlternate bool) string {
		if !hasAlternate {
			return "[" + scriptRunningFormat(base, doc, character) + "]"
		}
		return "if calc.odd(pg) { [" + scriptRunningFormat(alternate, doc, character) + "] } else { [" + scriptRunningFormat(base, doc, character) + "] }"
	}
	rendered := facing(body, alt, alt != "")
	if value, exists := cfg.Get(path + ".frontmatter-format"); exists && value != nil {
		alternate, hasAlternate := cfg.Get(path + ".alt-frontmatter-format")
		rendered = "if is-body { " + rendered + " } else { " + facing(cfg.String(path+".frontmatter-format", ""), cfg.String(path+".alt-frontmatter-format", ""), hasAlternate && alternate != nil) + " }"
	}
	return "#{ " + rendered + " }"
}

func scriptBodyStart(events []play.Event) int {
	for i, event := range events {
		switch event.Kind {
		case play.EventActHeader, play.EventSceneHeader, play.EventCharacter, play.EventDialogue, play.EventStageDirection, play.EventPropText, play.EventTransition:
			return i
		}
	}
	return -1
}

func scriptRunningFormat(format string, doc play.Document, character string) string {
	var output strings.Builder
	previous := 0
	for _, match := range scriptRunningTokenRE.FindAllStringSubmatchIndex(format, -1) {
		output.WriteString(escapeTypstContent(format[previous:match[0]]))
		token := format[match[2]:match[3]]
		switch token {
		case "title", "author":
			output.WriteString(escapeTypstContent(doc.Metadata[token]))
		case "character":
			output.WriteString(escapeTypstContent(character))
		case "page":
			output.WriteString(`#counter(page).display("1")`)
		case "total-pages":
			output.WriteString(`#numbering("1", counter(page).final().first())`)
		case "part", "part-number", "part-prefix", "part-full", "chapter", "chapter-number", "chapter-prefix", "chapter-full":
		default:
			output.WriteString(escapeTypstContent(format[match[0]:match[1]]))
		}
		previous = match[1]
	}
	output.WriteString(escapeTypstContent(format[previous:]))
	return output.String()
}

type scriptTemplateData struct {
	Cover                                              *scriptCoverData
	RunningHeader, RunningFooter                       scriptRunningMatter
	Page, Margin                                       string
	Edges                                              config.MarginEdges
	RootFont, HeadingFont, MonoFont                    typstFontData
	DialogueSameLine                                   bool
	SpeechSpace, DialogueIndent, DialogueWrap          string
	SpeakerFont                                        typstFontData
	SpeakerContent, SpeakerAlign                       string
	SpeakerIndent                                      string
	InstructionOpen, InstructionClose                  string
	InstructionInline                                  bool
	InstructionPrefix, InstructionSuffix               string
	InstructionAlign                                   string
	InstructionFont                                    typstFontData
	DialogueFont                                       typstFontData
	DirectionSpace, DirectionAfter, DirectionAlign     string
	DirectionIndent                                    string
	DirectionOpen, DirectionClose                      string
	DirectionFont                                      typstFontData
	TransitionSpace, TransitionAlign, TransitionIndent string
	TransitionFont                                     typstFontData
	ActSpace, ActAlign, ActOpen, ActClose              string
	ActFont                                            typstFontData
	SceneSpace, SceneAfter, SceneAlign                 string
	SceneFont                                          typstFontData
	SceneOpen, SceneClose                              string
	FrontmatterSpace, FrontmatterAlign                 string
	FrontmatterFont                                    typstFontData
	FrontmatterParagraphFont                           typstFontData
	HasTitle, HasSubtitle, HasAuthor                   bool
	AuthorGrouped, AuthorBottom, HasFooter             bool
	TitlePageEnabled, TitlePageNumber                  bool
	TitleSkipHeader, TitleSkipFooter                   bool
	Title, Subtitle, Author, AuthorPrefixInline        string
	AuthorPrefixLines                                  []string
	TitleAlign, TitleOffset                            string
	TitleFont, SubtitleFont, AuthorFont                typstFontData
	DateFont, VersionFont                              typstFontData
	SubtitleSpace, AuthorSpace                         string
	FooterLeft, FooterRight                            string
	Body                                               string
}

type typstFontData struct {
	Family, Size, Weight, Stretch, Style, LetterSpacing, Case string
}

func renderPlayDocument(doc play.Document, cfg config.Config, format play.Format, target string, toStdout bool, force bool, stdout io.Writer) error {
	return renderPlayDocumentForSource(doc, cfg, format, "", target, toStdout, force, stdout, io.Discard)
}

func renderPlayDocumentForSource(doc play.Document, cfg config.Config, format play.Format, sourceDocument, target string, toStdout bool, force bool, stdout, stderr io.Writer) error {
	cover, cleanup, err := prepareCoverForRender(cfg, sourceDocument, stderr)
	if err != nil {
		return err
	}
	defer cleanup()
	source, err := renderPlayTypstWithCover(doc, cfg, format, cover)
	if err != nil {
		return err
	}
	if target != "" && strings.HasSuffix(strings.ToLower(target), ".typ") {
		if err := os.WriteFile(target, []byte(source), 0o644); err != nil {
			return fmt.Errorf("cannot write to %s: %w", target, err)
		}
		return nil
	}
	if toStdout && writerIsTerminal(stdout) && !force {
		return fmt.Errorf("PDF is binary output. Refusing to write to terminal\nUse a target file, redirect stdout, or pass --force to override")
	}
	typstDir := ""
	if cover != nil {
		typstDir = filepath.Dir(cover.SourcePath)
	}
	return compilePlayTypstInDir(source, target, toStdout, stdout, typstDir)
}

func renderPlayTypst(doc play.Document, cfg config.Config, format play.Format) (string, error) {
	return renderPlayTypstWithCover(doc, cfg, format, nil)
}

func renderPlayTypstWithCover(doc play.Document, cfg config.Config, format play.Format, cover *coverImagePlan) (string, error) {
	return renderPlayTypstWithCoverActor(doc, cfg, format, cover, actorProjection{})
}

func renderPlayTypstWithCoverActor(doc play.Document, cfg config.Config, format play.Format, cover *coverImagePlan, actor actorProjection) (string, error) {
	data, err := newScriptTemplateDataWithCoverActor(doc, cfg, format, cover, actor)
	if err != nil {
		return "", err
	}
	raw, err := folio.Assets.ReadFile("templates/script.typ")
	if err != nil {
		return "", fmt.Errorf("loading script Typst template: %w", err)
	}
	tmpl, err := template.New("script.typ").Funcs(template.FuncMap{"caseArg": typstutil.CaseArgument}).Parse(string(raw))
	if err != nil {
		return "", fmt.Errorf("parsing script Typst template: %w", err)
	}
	var output bytes.Buffer
	if err := tmpl.Execute(&output, data); err != nil {
		return "", fmt.Errorf("executing script Typst template: %w", err)
	}
	return output.String(), nil
}

func newScriptTemplateData(doc play.Document, cfg config.Config, format play.Format) (scriptTemplateData, error) {
	return newScriptTemplateDataWithCoverActor(doc, cfg, format, nil, actorProjection{})
}

func newScriptTemplateDataWithCover(doc play.Document, cfg config.Config, format play.Format, cover *coverImagePlan) (scriptTemplateData, error) {
	return newScriptTemplateDataWithCoverActor(doc, cfg, format, cover, actorProjection{})
}

func newScriptTemplateDataWithCoverActor(doc play.Document, cfg config.Config, format play.Format, cover *coverImagePlan, actor actorProjection) (scriptTemplateData, error) {
	var fontErr error
	font := func(path string) typstFontData {
		if fontErr != nil {
			return typstFontData{}
		}
		value, err := cfg.Font(path)
		if err != nil {
			fontErr = err
			return typstFontData{}
		}
		return typstFontData{
			Family: escapeTypstString(value.Family), Size: value.Size,
			Weight: typstWeight(value.Weight), Stretch: value.Stretch, Case: value.Case,
			Style: typstStyle(value.Style), LetterSpacing: value.LetterSpacing,
		}
	}
	data := scriptTemplateData{
		RunningHeader: scriptRunningMatter{Enabled: cfg.Bool("folio.page-header.enabled", false), Font: font("folio.page-header.font"), Format: scriptRunningFormats(doc, cfg, "folio.page-header", "[title] • [chapter] • [author]", actor.Primary)},
		RunningFooter: scriptRunningMatter{Enabled: cfg.Bool("folio.page-footer.enabled", true), Font: font("folio.page-footer.font"), Format: scriptRunningFormats(doc, cfg, "folio.page-footer", "[page]", actor.Primary)},
		Edges:         cfg.ScriptMargins(),
		Page:          cfg.String("folio.page", "a4"), Margin: cfg.String("folio.margin", "25mm"),
		RootFont:                 font("folio.font"),
		HeadingFont:              font("folio.heading.font"),
		MonoFont:                 font("folio.mono.font"),
		SpeechSpace:              cfg.String("folio.positioning.speech.space-before", "1.6em"),
		DialogueIndent:           typstDimension(cfg.String("folio.positioning.speech.dialogue.indent", "0")),
		DialogueWrap:             cfg.String("folio.positioning.speech.dialogue.wrap-indent", "7em"),
		DialogueSameLine:         cfg.String("folio.positioning.speech.dialogue.placement", "same-line") == "same-line",
		SpeakerFont:              font("folio.positioning.speech.speaker.font"),
		InstructionFont:          font("folio.positioning.speech.speech-instruction.font"),
		DialogueFont:             font("folio.positioning.speech.dialogue.font"),
		SpeakerAlign:             validAlign(cfg.String("folio.positioning.speech.speaker.align", "left")),
		SpeakerIndent:            typstDimension(cfg.String("folio.positioning.speech.speaker.indent", "0")),
		InstructionPrefix:        instructionDelimiter(cfg.String("folio.positioning.speech.speech-instruction.prefix", "(")),
		InstructionSuffix:        instructionDelimiter(cfg.String("folio.positioning.speech.speech-instruction.suffix", ")")),
		InstructionAlign:         validAlign(cfg.String("folio.positioning.speech.speech-instruction.align", "left")),
		InstructionInline:        cfg.String("folio.positioning.speech.speech-instruction.placement", "same-line") == "same-line",
		DirectionSpace:           cfg.String("folio.positioning.stage-direction.space-before", "1.6em"),
		DirectionAfter:           cfg.String("folio.positioning.stage-direction.space-after", "0.6em"),
		DirectionAlign:           validAlign(cfg.String("folio.positioning.stage-direction.align", "left")),
		DirectionIndent:          typstDimension(cfg.String("folio.positioning.stage-direction.indent", "0")),
		DirectionFont:            font("folio.positioning.stage-direction.font"),
		DirectionOpen:            escapeTypstContent(cfg.String("folio.positioning.stage-direction.prefix", "")),
		DirectionClose:           escapeTypstContent(cfg.String("folio.positioning.stage-direction.suffix", "")),
		TransitionSpace:          cfg.String("folio.positioning.transition.space-before", "1.6em"),
		TransitionAlign:          validAlign(cfg.String("folio.positioning.transition.align", "right")),
		TransitionIndent:         typstDimension(cfg.String("folio.positioning.transition.indent", "0")),
		TransitionFont:           font("folio.positioning.transition.font"),
		ActSpace:                 cfg.String("folio.positioning.act-header.space-before", "0em"),
		ActAlign:                 validAlign(cfg.String("folio.positioning.act-header.align", "center")),
		ActFont:                  font("folio.positioning.act-header.font"),
		SceneSpace:               cfg.String("folio.positioning.scene-header.space-before", "2em"),
		SceneAfter:               cfg.String("folio.positioning.scene-header.space-after", "0.5em"),
		SceneAlign:               validAlign(cfg.String("folio.positioning.scene-header.align", "left")),
		SceneFont:                font("folio.positioning.scene-header.font"),
		FrontmatterSpace:         cfg.String("folio.positioning.frontmatter.header.space-before", "2em"),
		FrontmatterAlign:         validAlign(cfg.String("folio.positioning.frontmatter.header.align", "left")),
		FrontmatterFont:          font("folio.positioning.frontmatter.header.font"),
		FrontmatterParagraphFont: font("folio.positioning.frontmatter.paragraph.font"),
		TitlePageEnabled:         cfg.Bool("folio.title-page.enabled", true),
		TitlePageNumber:          cfg.Bool("folio.title-page.page-number", false),
		TitleSkipHeader:          cfg.Bool("folio.title-page.skip-header", true),
		TitleSkipFooter:          cfg.Bool("folio.title-page.skip-footer", true),
		Title:                    escapeTypstContent(doc.Metadata["title"]), Subtitle: escapeTypstContent(doc.Metadata["subtitle"]), Author: escapeTypstContent(doc.Metadata["author"]),
		TitleAlign: validAlign(cfg.String("folio.title-page.title.align", "center")), TitleFont: font("folio.title-page.title.font"),
		SubtitleSpace: cfg.String("folio.title-page.subtitle.space-before", "1em"), SubtitleFont: font("folio.title-page.subtitle.font"),
		AuthorSpace: cfg.String("folio.title-page.author.space-before", "2em"), AuthorFont: font("folio.title-page.author.font"),
		DateFont: font("folio.title-page.date.font"), VersionFont: font("folio.title-page.version.font"),
	}
	for path, matter := range map[string]*scriptRunningMatter{"folio.page-header": &data.RunningHeader, "folio.page-footer": &data.RunningFooter} {
		align, err := scriptRunningAlign(cfg.String(path+".align", "center"))
		if err != nil {
			return scriptTemplateData{}, fmt.Errorf("%s.align: %w", path, err)
		}
		matter.Align = align
		matter.DistanceFromEdge = typstDimension(cfg.String(path+".distance-from-edge", "20mm"))
		matter.ContentPaddingAfter = typstDimension(cfg.String(path+".content-padding-after", "10mm"))
		for name, value := range map[string]string{"distance-from-edge": matter.DistanceFromEdge, "content-padding-after": matter.ContentPaddingAfter} {
			if !dimensionRE.MatchString(value) {
				return scriptTemplateData{}, fmt.Errorf("invalid %s.%s value %q", path, name, value)
			}
		}
	}
	if fontErr != nil {
		return scriptTemplateData{}, fontErr
	}
	data.SubtitleSpace = coverPadding(data.SubtitleSpace, typstPoints(data.SubtitleFont.Size, typstPoints(data.RootFont.Size, 11)))
	if actor.Primary != "" {
		originalTitle, originalSubtitle := doc.Metadata["title"], doc.Metadata["subtitle"]
		data.Title = escapeTypstContent(actor.Primary)
		switch {
		case originalTitle != "" && originalSubtitle != "":
			data.Subtitle = escapeTypstContent(originalTitle + ": " + originalSubtitle)
		case originalTitle != "":
			data.Subtitle = escapeTypstContent(originalTitle)
		default:
			data.Subtitle = escapeTypstContent(originalSubtitle)
		}
	}
	data.AuthorPrefixInline, data.AuthorPrefixLines = authorPrefix(cfg.String("folio.title-page.author.prefix", ""))
	data.HasTitle, data.HasSubtitle, data.HasAuthor = data.Title != "", data.Subtitle != "", data.Author != ""
	authorPosition := cfg.String("folio.title-page.author.position", "group")
	if authorPosition != "group" && authorPosition != "bottom-center" {
		return scriptTemplateData{}, fmt.Errorf("folio.title-page.author.position must be group or bottom-center; got %q", authorPosition)
	}
	if !data.TitlePageEnabled {
		authorPosition = "group"
	}
	data.AuthorGrouped = data.HasAuthor && authorPosition == "group"
	data.AuthorBottom = data.HasAuthor && authorPosition == "bottom-center"
	data.SpeakerContent = caseExpression(cfg.String("folio.positioning.speech.speaker.case-transform", "upper"), escapeTypstContent(cfg.String("folio.positioning.speech.speaker.prefix", ""))+"#name"+escapeTypstContent(cfg.String("folio.positioning.speech.speaker.suffix", ":")))
	data.ActOpen, data.ActClose = caseDelimiters(cfg.String("folio.positioning.act-header.case-transform", "as-written"))
	data.SceneOpen, data.SceneClose = caseDelimiters(cfg.String("folio.positioning.scene-header.case-transform", "as-written"))
	titleOffset, dodgeFactor, err := scriptTitlePosition(cfg.String("folio.title-page.title.position", "third"))
	if err != nil {
		return scriptTemplateData{}, err
	}
	data.TitleOffset = titleOffset
	data.FooterLeft, data.FooterRight = titleFooter(doc, cfg, data.DateFont, data.VersionFont)
	data.HasFooter = data.FooterLeft != "" || data.AuthorBottom || data.FooterRight != ""
	data.Body = renderPlayBodyForPlan(doc, cfg, format, actor.Plan)
	if cover != nil {
		data.Cover = scriptCoverTemplateData(cover, data, dodgeFactor)
	}
	if err := validateScriptData(data); err != nil {
		return scriptTemplateData{}, err
	}
	return data, nil
}

func scriptCoverTemplateData(plan *coverImagePlan, data scriptTemplateData, dodgeFactor string) *scriptCoverData {
	textFill, washFill := coverTreatmentColours(plan.Config.OverlayWashTreatment, plan.Config.OverlayWashOpacity)
	backdropTextFill, backdropWashFill := coverTreatmentColours(plan.Config.BackdropWashTreatment, plan.Config.BackdropWashOpacity)
	backdropPath := ""
	if plan.BackdropPath != "" {
		backdropPath = escapeTypstString(filepath.Base(plan.BackdropPath))
	}
	backdropFill := "none"
	if plan.Config.BackdropSolidColor != "" {
		backdropFill = fmt.Sprintf(`rgb(%q)`, plan.Config.BackdropSolidColor)
	}
	rootFontPoints := typstPoints(data.RootFont.Size, 11)
	return &scriptCoverData{
		Mode: plan.Config.Mode, Placement: plan.Config.Placement, BackdropMode: plan.Config.BackdropMode,
		ImagePath: escapeTypstString(filepath.Base(plan.SourcePath)), BlurredPath: escapeTypstString(filepath.Base(plan.BlurredPath)),
		BackdropPath: backdropPath,
		Width:        fmt.Sprintf("%.6gmm", plan.RenderedWidthMM), Height: fmt.Sprintf("%.6gmm", plan.RenderedHeightMM),
		PageWidth: fmt.Sprintf("%.6gmm", plan.PageWidthMM), PageHeight: fmt.Sprintf("%.6gmm", plan.PageHeightMM),
		WashFill: washFill, TextFill: textFill,
		BackdropFill: backdropFill, BackdropWashFill: backdropWashFill, BackdropTextFill: backdropTextFill,
		TitlePadding:  coverPadding(plan.Config.OverlayPadding, populatedFontSize(data)),
		FooterPadding: coverPadding(plan.Config.OverlayPadding, footerFontSize(data)), DodgeFactor: dodgeFactor,
		DodgePadding: coverPadding(plan.Config.DodgePadding, rootFontPoints),
		HasUpper:     data.HasTitle || data.HasSubtitle,
		HasLower:     data.AuthorGrouped,
		HasBlur:      plan.Config.OverlayBlur != "0mm",
	}
}

func coverTreatmentColours(treatment string, opacity float64) (string, string) {
	textFill, base := "black", "FFFFFF"
	if treatment == "dark" {
		textFill, base = "white", "000000"
	}
	alpha := int(opacity*255 + 0.5)
	return textFill, fmt.Sprintf(`rgb("#%s%02X")`, base, alpha)
}

func scriptTitlePosition(value string) (offset, dodgeFactor string, err error) {
	value = strings.ToLower(strings.TrimSpace(value))
	switch value {
	case "", "third":
		return "30%", "1 / 3", nil
	case "center":
		// Preserve the established ordinary/overlay title offset while retaining
		// true centring inside a dodge region.
		return "40%", "1 / 2", nil
	}
	if !strings.HasSuffix(value, "%") {
		return "", "", fmt.Errorf("folio.title-page.title.position must be third, center, or a percentage from 0%% through 100%%; got %q", value)
	}
	number, parseErr := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(value, "%")), 64)
	if parseErr != nil || math.IsNaN(number) || math.IsInf(number, 0) || number < 0 || number > 100 {
		return "", "", fmt.Errorf("folio.title-page.title.position must be third, center, or a percentage from 0%% through 100%%; got %q", value)
	}
	percentage := strconv.FormatFloat(number, 'f', -1, 64)
	factor := strconv.FormatFloat(number/100, 'f', -1, 64)
	return percentage + "%", factor, nil
}

func populatedFontSize(data scriptTemplateData) float64 {
	root := typstPoints(data.RootFont.Size, 11)
	maximum := 0.0
	for _, item := range []struct {
		present bool
		size    string
	}{{data.HasTitle, data.TitleFont.Size}, {data.HasSubtitle, data.SubtitleFont.Size}, {data.AuthorGrouped, data.AuthorFont.Size}} {
		if value := typstPoints(item.size, root); item.present && value > maximum {
			maximum = value
		}
	}
	if maximum == 0 {
		maximum = root
	}
	return maximum
}

func footerFontSize(data scriptTemplateData) float64 {
	root := typstPoints(data.RootFont.Size, 11)
	maximum := typstPoints(data.DateFont.Size, root)
	if value := typstPoints(data.VersionFont.Size, root); value > maximum {
		maximum = value
	}
	if value := typstPoints(data.AuthorFont.Size, root); data.AuthorBottom && value > maximum {
		maximum = value
	}
	return maximum
}

func coverPadding(value string, emPoints float64) string {
	value = strings.TrimSpace(value)
	if !strings.HasSuffix(value, "em") {
		return value
	}
	number, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(value, "em")), 64)
	if err != nil {
		return value
	}
	return fmt.Sprintf("%.6gpt", number*emPoints)
}

func typstPoints(value string, emPoints float64) float64 {
	value = strings.TrimSpace(value)
	for _, unit := range []struct {
		suffix string
		scale  float64
	}{{"pt", 1}, {"mm", 72 / 25.4}, {"cm", 720 / 25.4}, {"in", 72}, {"em", emPoints}} {
		if !strings.HasSuffix(value, unit.suffix) {
			continue
		}
		number, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(value, unit.suffix)), 64)
		if err == nil {
			return number * unit.scale
		}
	}
	return 0
}

func authorPrefix(value string) (string, []string) {
	if !strings.Contains(value, "\n") {
		return escapeTypstContent(value), nil
	}
	var lines []string
	for _, line := range strings.Split(value, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, escapeTypstContent(line))
		}
	}
	return "", lines
}

func typstDimension(value string) string {
	if strings.TrimSpace(value) == "0" {
		return "0pt"
	}
	return value
}

func renderPlayBody(doc play.Document, cfg config.Config, format play.Format) string {
	return renderPlayBodyForPlan(doc, cfg, format, nil)
}

func renderPlayBodyForPlan(doc play.Document, cfg config.Config, format play.Format, actor *play.ActorPlan) string {
	footnotes := map[string][]string{}
	for _, event := range doc.Events {
		if event.Kind == play.EventFootnote {
			paragraphs := event.Paragraphs
			if len(paragraphs) == 0 {
				paragraphs = []string{event.Text}
			}
			footnotes[event.Name] = paragraphs
		}
	}
	var lines []string
	bodyStart := scriptBodyStart(doc.Events)
	firstAct := true
	for i := 0; i < len(doc.Events); i++ {
		event := doc.Events[i]
		if i == bodyStart {
			if event.Kind == play.EventActHeader && cfg.Bool("folio.title-page.enabled", true) && cfg.Bool("folio.positioning.act-header.page-break-before", true) {
				lines = append(lines, "#pagebreak(weak: true)")
			}
			// Read the final boundary page in running contexts: the first body's header
			// precedes this marker in source order but belongs to the same physical page.
			lines = append(lines, `#context { state("folio-script-body-page", 0).update(counter(page).get().first()) }`)
		}
		switch event.Kind {
		case play.EventFrontMatter, play.EventFootnote, play.EventCharacterTableEnd:
		case play.EventActHeader:
			// Compact titles and introductory content share the first act's page;
			// only subsequent acts retain their configured explicit break.
			if i != bodyStart && (!firstAct || cfg.Bool("folio.title-page.enabled", true)) && cfg.Bool("folio.positioning.act-header.page-break-before", true) {
				lines = append(lines, "#pagebreak(weak: true)")
			}
			firstAct = false
			lines = append(lines, "#act-header["+inlineTypst(event.Text, footnotes, format)+"]")
		case play.EventSceneHeader:
			lines = append(lines, "#scene-header["+inlineTypst(event.Text, footnotes, format)+"]")
		case play.EventIntroHeader:
			lines = append(lines, "#frontmatter-header["+inlineTypst(event.Text, footnotes, format)+"]")
		case play.EventIntroText, play.EventSceneIntro:
			lines = append(lines, "#frontmatter-paragraph["+inlineTypst(event.Text, footnotes, format)+"]", "")
		case play.EventStageDirection:
			line := "#stage-direction[" + inlineTypst(event.Text, footnotes, format) + "]"
			lines = append(lines, actorHighlight(line, actor, i))
		case play.EventCharacter:
			name := escapeTypstString(event.Name)
			direction := ""
			if event.Direction != "" {
				direction = `, direction: "` + escapeTypstString(event.Direction) + `"`
			}
			var dialogue []string
			for i+1 < len(doc.Events) && doc.Events[i+1].Kind == play.EventDialogue {
				i++
				dialogue = append(dialogue, inlineTypst(doc.Events[i].Text, footnotes, format))
			}
			line := "#dialogue(\"" + name + "\"" + direction + ")[" + strings.Join(dialogue, " \\\n") + "]"
			lines = append(lines, actorHighlight(line, actor, i-len(dialogue)))
		case play.EventDialogue:
			lines = append(lines, "#root-text["+inlineTypst(event.Text, footnotes, format)+"]", "")
		case play.EventPropText:
			lines = append(lines, "#prop-text["+inlineTypst(event.Text, footnotes, format)+"]")
		case play.EventTransition:
			content := caseExpression(cfg.String("folio.positioning.transition.case-transform", "upper"), inlineTypst(event.Text, footnotes, format))
			lines = append(lines, "#transition["+content+"]")
		case play.EventCharacterTableStart:
			var rows []string
			for i+1 < len(doc.Events) && doc.Events[i+1].Kind == play.EventCharacterTableRow {
				i++
				row := doc.Events[i]
				primary, _ := play.ParseCastName(row.Name)
				rows = append(rows, "[#root-text["+inlineTypst(primary, footnotes, format)+"]], [#root-text["+inlineTypst(row.Text, footnotes, format)+"]],")
			}
			lines = append(lines, "#frontmatter-header["+inlineTypst(defaultString(event.Text, "Characters"), footnotes, format)+"]", "#table(columns: (30%, 1fr), stroke: none,", strings.Join(rows, "\n"), ")")
		}
	}
	return strings.Join(lines, "\n")
}

func actorHighlight(content string, actor *play.ActorPlan, eventIndex int) string {
	if actor == nil || !actor.Selected[eventIndex] {
		return content
	}
	return typstutil.HighlightOpen + content + "]"
}

func inlineTypst(text string, footnotes map[string][]string, format play.Format) string {
	nodes, err := source.ScriptInline(string(format), text, footnotes)
	if err != nil {
		return escapeTypstContent(text)
	}
	rendered, err := source.TypstInline(nodes, footnotes, string(format))
	if err != nil {
		return escapeTypstContent(text)
	}
	return rendered
}

func replaceMarkup(text string, expression *regexp.Regexp, render func(string) string, protect func(string) string) string {
	return expression.ReplaceAllStringFunc(text, func(match string) string {
		parts := expression.FindStringSubmatch(match)
		return protect(render(parts[1]))
	})
}

func escapeTypstContent(value string) string {
	return typstutil.EscapeContent(value)
}

func escapeTypstString(value string) string {
	return typstutil.EscapeString(value)
}

func validateScriptData(data scriptTemplateData) error {
	for name, value := range map[string]string{
		"font-size": data.RootFont.Size, "margin": data.Margin, "speech spacing": data.SpeechSpace, "dialogue indent": data.DialogueIndent, "dialogue wrap": data.DialogueWrap,
		"speaker indent": data.SpeakerIndent, "direction spacing": data.DirectionSpace, "direction after": data.DirectionAfter, "direction indent": data.DirectionIndent, "transition spacing": data.TransitionSpace, "transition indent": data.TransitionIndent,
		"act spacing": data.ActSpace, "act size": data.ActFont.Size,
		"scene spacing": data.SceneSpace, "scene after": data.SceneAfter, "scene size": data.SceneFont.Size,
		"frontmatter spacing": data.FrontmatterSpace, "frontmatter size": data.FrontmatterFont.Size,
		"title size": data.TitleFont.Size, "subtitle spacing": data.SubtitleSpace, "subtitle size": data.SubtitleFont.Size,
		"author spacing": data.AuthorSpace, "author size": data.AuthorFont.Size,
	} {
		if !dimensionRE.MatchString(value) {
			return fmt.Errorf("invalid %s value %q", name, value)
		}
	}
	if !pageRE.MatchString(data.Page) {
		return fmt.Errorf("invalid page value %q", data.Page)
	}
	return nil
}

func compilePlayTypst(source string, target string, toStdout bool, stdout io.Writer) error {
	return compilePlayTypstInDir(source, target, toStdout, stdout, "")
}

func compilePlayTypstInDir(source string, target string, toStdout bool, stdout io.Writer, typstDir string) error {
	typstFile, err := os.CreateTemp(typstDir, "folio-script-*.typ")
	if err != nil {
		return fmt.Errorf("creating temporary Typst source: %w", err)
	}
	typstPath := typstFile.Name()
	defer os.Remove(typstPath)
	if _, err := typstFile.WriteString(source); err != nil {
		typstFile.Close()
		return fmt.Errorf("writing temporary Typst source: %w", err)
	}
	if err := typstFile.Close(); err != nil {
		return fmt.Errorf("closing temporary Typst source: %w", err)
	}
	outputPath := target
	publicationPath := ""
	if toStdout {
		pdfFile, err := os.CreateTemp("", "folio-script-*.pdf")
		if err != nil {
			return fmt.Errorf("creating temporary PDF: %w", err)
		}
		outputPath = pdfFile.Name()
		pdfFile.Close()
		defer os.Remove(outputPath)
	} else {
		dir := filepath.Dir(target)
		pdfFile, err := os.CreateTemp(dir, ".folio-script-*.pdf")
		if err != nil {
			return fmt.Errorf("creating temporary PDF beside %s: %w", target, err)
		}
		outputPath = pdfFile.Name()
		if err := pdfFile.Close(); err != nil {
			_ = os.Remove(outputPath)
			return fmt.Errorf("closing temporary PDF beside %s: %w", target, err)
		}
		defer os.Remove(outputPath)
		publicationPath = target
	}
	if err := typstutil.Compile(typstPath, outputPath); err != nil {
		if strings.Contains(err.Error(), "folio-cover-upper-overflow") {
			return fmt.Errorf("folio.cover-image dodge upper group does not fit its available region")
		}
		if strings.Contains(err.Error(), "folio-cover-lower-overflow") {
			return fmt.Errorf("folio.cover-image dodge lower group does not fit its available region")
		}
		return err
	}
	if toStdout {
		raw, err := os.ReadFile(outputPath)
		if err != nil {
			return fmt.Errorf("reading temporary PDF: %w", err)
		}
		_, err = stdout.Write(raw)
		return err
	}
	if err := os.Rename(outputPath, publicationPath); err != nil {
		return fmt.Errorf("publishing PDF %s: %w", publicationPath, err)
	}
	return nil
}

func writerIsTerminal(writer io.Writer) bool {
	file, ok := writer.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func titleFooter(doc play.Document, cfg config.Config, dateFont, versionFont typstFontData) (string, string) {
	slots := map[string][]string{}
	for _, item := range []struct {
		value, position string
		font            typstFontData
	}{
		{doc.Metadata["version"], cfg.String("folio.title-page.version.position", "bottom-right"), versionFont},
		{doc.Metadata["date"], cfg.String("folio.title-page.date.position", "bottom-left"), dateFont},
	} {
		if item.value != "" {
			slots[item.position] = append(slots[item.position], "#text("+item.font.Args()+")[#folio-font-stretch("+item.font.Stretch+typstutil.CaseArgument(item.font.Case)+")["+escapeTypstContent(item.value)+"]]")
		}
	}
	return strings.Join(slots["bottom-left"], " #linebreak() "), strings.Join(slots["bottom-right"], " #linebreak() ")
}

func (font typstFontData) Args() string {
	return fmt.Sprintf(`font: "%s", size: %s, weight: %s, stretch: 100%%, style: "%s", tracking: %s`,
		font.Family, font.Size, font.Weight, font.Style, font.LetterSpacing)
}

func typstWeight(value string) string {
	if _, err := strconv.Atoi(value); err == nil {
		return value
	}
	return `"` + escapeTypstString(strings.ToLower(strings.TrimSpace(value))) + `"`
}

func typstStyle(value string) string {
	if strings.EqualFold(strings.TrimSpace(value), "regular") {
		return "normal"
	}
	return strings.ToLower(strings.TrimSpace(value))
}

func caseExpression(transform string, content string) string {
	open, close := caseDelimiters(transform)
	return open + content + close
}

func caseDelimiters(transform string) (string, string) {
	switch transform {
	case "upper":
		return "#upper[", "]"
	case "lower":
		return "#lower[", "]"
	case "small-caps":
		return "#smallcaps[", "]"
	default:
		return "", ""
	}
}

func validAlign(value string) string {
	if alignRE.MatchString(value) {
		return value
	}
	return "left"
}

func defaultString(value string, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func instructionDelimiter(value string) string {
	if strings.ContainsAny(value, `\#$@*_`) {
		return escapeTypstContent(value)
	}
	return value
}
