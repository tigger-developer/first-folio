// ABOUTME: Resolves manuscript YAML roles into independent native prose styles.
// ABOUTME: Keeps manuscript defaults, font-relative units and generated-matter policy at the mode boundary.
package manuscript

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/tigger-developer/first-folio/internal/office"
)

func resolveLogoGeometry(cfg Config) error {
	layout, err := officeLayout(cfg)
	if err != nil {
		return err
	}
	a := cfg.Logo
	size, err := office.Points(a.Size, 0, 0)
	if err != nil {
		return err
	}
	scale := size / math.Max(a.Width, a.Height)
	a.WidthPT, a.HeightPT = a.Width*scale, a.Height*scale
	a.BottomOffsetPT, err = office.Points(a.BottomOffset, layout.Styles["FolioBody"].Size, 0)
	if err != nil {
		return err
	}
	page := layout.Page.WithMargin(cfg.Folio.Manuscript.TitlePage.Resolved)
	if a.WidthPT > page.Width-page.Left-page.Right-page.Gutter || a.HeightPT > page.Height-page.Top-page.Bottom {
		return fmt.Errorf("folio.publisher-logo.size does not fit the manuscript page")
	}
	return nil
}

// Reserve the visible title and footer rows before handing geometry to either writer.
func checkLogoFit(meta Metadata, cfg Config, officeOutput bool) error {
	a := cfg.Logo
	if a == nil {
		return nil
	}
	plan, err := officeLayout(cfg)
	if err != nil {
		return err
	}
	page := plan.Page.WithMargin(cfg.Folio.Manuscript.TitlePage.Resolved)
	width := page.Width - page.Left - page.Right - page.Gutter
	tp := cfg.Folio.Manuscript.TitlePage
	usableHeight := page.Height - page.Top - page.Bottom
	if a.BottomOffsetPT+a.HeightPT > usableHeight {
		return fmt.Errorf("folio.publisher-logo.bottom-offset does not fit the manuscript page")
	}
	if !tp.IncludeWordCount || meta.WordCount == "" {
		return nil
	}
	if !officeOutput && cfg.Folio.Manuscript.Style != "us" && tp.WordCount.Align == "group" {
		// The British Typst footer begins below the text area's bottom margin.
		return nil
	}
	placement := officeTitlePlacement("Wordcount", tp.WordCount.Align, tp)

	style := plan.Styles["FolioWordcount"]
	textWidth := math.Min(width, office.TextWidth(meta.WordCount, style))
	textHeight := office.CapHeight(style) + 0.65*style.Size
	x := (width - textWidth) / 2
	switch placement.Horizontal {
	case "left":
		x = 0
	case "right":
		x = width - textWidth
	}
	y := (usableHeight - textHeight) / 2
	switch placement.Vertical {
	case "bottom":
		y = 0
	case "top":
		y = usableHeight - textHeight
	}
	if officeOutput && tp.Resolved == nil && cfg.Folio.Manuscript.Resolved == nil {
		y += page.Bottom - page.Right
	}
	left := (width - a.WidthPT) / 2
	if left < x+textWidth && x < left+a.WidthPT && a.BottomOffsetPT < y+textHeight && y < a.BottomOffsetPT+a.HeightPT {
		return fmt.Errorf("folio.publisher-logo.bottom-offset: publisher logo overlaps the title-page word count")
	}

	return nil
}
func officeLayout(cfg Config) (office.Prose, error) {
	ms := cfg.Folio.Manuscript
	p := office.Prose{Anchors: map[string]string{}, Styles: map[string]office.Style{}, Boundaries: map[string]office.Boundary{}, Placements: map[string]office.Placement{}, Images: map[string][]byte{}, InitialNumberFormat: ms.PageNumbering.FrontmatterFormat}
	p.Ends = map[string]office.Boundary{}
	body, err := office.ResolveStyle(ms.Font, 12)
	if err != nil {
		return p, err
	}
	base := body.Size
	length := func(value string, em, extent float64) float64 {
		v, e := office.Points(value, em, extent)
		if err == nil {
			err = e
		}
		return v
	}
	body.Line = (office.CapHeight(body) + 0.65*base) * parseMultiplier(ms.LineSpacing)
	body.After = length(ms.ParagraphSpacing, base, 0)
	body.First = length(ms.ParagraphIndent, base, 0)
	body.Hyphenate = ms.Hyphenation == "true" || ms.Hyphenation == "auto" && ms.Justify != nil && *ms.Justify
	body.Widow = ms.WidowOrphanControl != nil && *ms.WidowOrphanControl
	if ms.Justify != nil && *ms.Justify {
		body.Align = "justify"
	}
	p.Styles["FolioBody"] = body
	for _, name := range []string{"Normal", "BodyText", "FirstParagraph", "Compact", "ListParagraph", "Text_20_body", "Standard", "Table_20_Contents", "Table_20_Heading"} {
		p.Styles[name] = body
	}
	p.ListBefore = length(ms.List.SpaceBefore, base, 0)
	p.ListAfter = length(ms.List.SpaceAfter, base, 0)
	p.TableBefore = length(ms.Table.SpaceBefore, base, 0)
	p.TableAfter = length(ms.Table.SpaceAfter, base, 0)
	opening := body
	opening.First = 0
	p.Styles["FolioOpening"] = opening
	addFont := func(name string, font FontConfig) office.Style {
		s, e := office.ResolveStyle(font, base)
		if err == nil {
			err = e
		}
		s.Line = body.Line
		s.After = body.After
		p.Styles[name] = s
		return s
	}
	if ms.Signature.Font.Size != "" {
		credit := addFont("FolioSignature", ms.Signature.Font)
		credit.Before = length(ms.Signature.Before, credit.Size, 0)
		credit.After = length(ms.Signature.After, credit.Size, 0)
		credit.Line = (office.CapHeight(credit) + 0.65*credit.Size) * parseMultiplier(ms.LineSpacing)
		credit.Align = ms.Signature.Align
		credit.KeepTogether = true
		for _, role := range ms.Signature.lineRoles() {
			if role.spec == nil {
				continue
			}
			child, e := office.ResolveStyle(role.spec.Font, credit.Size)
			if e != nil {
				return p, e
			}
			child.Character = true
			credit.Line = math.Max(credit.Line, (office.CapHeight(child)+0.65*child.Size)*parseMultiplier(ms.LineSpacing))
			p.Styles[role.style] = child
		}
		p.Styles["FolioSignature"] = credit
	}
	heading := addFont("FolioHeading", ms.Heading.Font)
	heading.KeepNext = true
	p.Styles["FolioHeading"] = heading
	quote := addFont("FolioQuote", ms.QuotedBlock.Font)
	quote.Left = length(ms.QuotedBlock.Indent.Value, base, 0)
	quote.Before = length(ms.QuotedBlock.SpaceBefore.Value, base, 0)
	quote.After += length(ms.QuotedBlock.SpaceAfter.Value, base, 0)
	quote.Hyphenate = body.Hyphenate
	p.Styles["FolioQuote"] = quote
	mono := addFont("FolioMono", ms.Mono.Font)
	code := addFont("FolioCode", ms.CodeBlock.Font)
	code.Left = length(ms.CodeBlockIndent.Value, base, 0)
	code.Before = length(ms.CodeBlock.SpaceBefore, base, 0)
	code.After += length(ms.CodeBlock.SpaceAfter, base, 0)
	code.Hyphenate = false
	p.Styles["FolioCode"] = code
	mono.Character = true
	p.Styles["VerbatimChar"] = mono
	p.Styles["SourceText"] = mono
	p.Styles["Source_20_Text"] = mono
	p.Styles["FolioMono"] = mono
	p.Styles["SourceCode"] = code
	p.Styles["Preformatted_20_Text"] = code
	note := body
	note.Size *= 0.85
	note.First = 0
	note.Line = office.CapHeight(note) + 0.65*note.Size
	p.Styles["FootnoteText"] = note
	p.Styles["Footnote"] = note
	scene := body
	scene.Align = "center"
	scene.First = 0
	scene.Before = base
	scene.After += base
	p.Styles["FolioScene"] = scene
	for _, pair := range []struct {
		name string
		font FontConfig
	}{{"Title", ms.TitlePage.Title.Font}, {"Subtitle", ms.TitlePage.Subtitle.Font}, {"Author", ms.TitlePage.Author.Font}, {"Date", ms.TitlePage.Date.Font}, {"Wordcount", ms.TitlePage.WordCount.Font}, {"Version", ms.TitlePage.Version.Font}, {"Contact", ms.TitlePage.Contact.Font}, {"Copyright", ms.Copyright.Font}, {"CopyrightLabel", ms.Copyright.Label.Font}, {"Contents", ms.TOC.Font}, {"ContentsHeading", ms.TOC.Heading.Font}} {
		addFont("Folio"+pair.name, pair.font)
	}
	copyright := p.Styles["FolioCopyright"]
	copyright.Line = office.CapHeight(copyright) + (parseMultiplier(ms.Copyright.LineSpacing)-1)*copyright.Size
	copyright.After = copyright.Size*0.8 + length(ms.Copyright.BlockSpacing, copyright.Size, 0)
	copyright.Align = ms.Copyright.Align
	p.Styles["FolioCopyright"] = copyright
	label := p.Styles["FolioCopyrightLabel"]
	label.Character = true
	p.Styles["FolioCopyrightLabel"] = label
	contents := p.Styles["FolioContents"]
	contents.Line = (office.CapHeight(contents) + 0.65*contents.Size) * parseMultiplier(ms.TOC.LineSpacing)
	contents.After = 0
	p.Styles["FolioContents"] = contents
	if err != nil {
		return p, err
	}
	p.Page.Width, p.Page.Height, err = office.Paper(ms.Page)
	if err != nil {
		return p, err
	}
	margin := length(ms.Margin, base, 0)
	p.Page.Top = margin
	p.Page.Bottom = margin
	p.Page.Left = margin
	p.Page.Right = margin
	p.Page = p.Page.WithMargin(ms.Resolved)
	p.Page.Gutter = length(ms.Gutter, base, 0)
	if credit, ok := p.Styles["FolioSignature"]; ok {
		width := p.Page.Width - p.Page.Left - p.Page.Right - p.Page.Gutter
		credit.Left, credit.Right = ms.Signature.inset(length(ms.Signature.Indent, credit.Size, width))
		p.Styles["FolioSignature"] = credit
	}
	bands := []struct {
		target               *office.Band
		font                 FontConfig
		enabled              bool
		format, alt          string
		front, frontAlt      *string
		align, edge, padding string
	}{
		{&p.Page.Header, ms.PageHeader.Font, ms.PageHeader.Enabled, ms.PageHeader.Format, ms.PageHeader.AltFormat, ms.PageHeader.FrontmatterFormat, ms.PageHeader.AltFrontmatterFormat, ms.PageHeader.Align, ms.PageHeader.DistanceFromEdge, ms.PageHeader.ContentPaddingAfter},
		{&p.Page.Footer, ms.PageFooter.Font, ms.PageFooter.Enabled != nil && *ms.PageFooter.Enabled, ms.PageFooter.Format, ms.PageFooter.AltFormat, ms.PageFooter.FrontmatterFormat, ms.PageFooter.AltFrontmatterFormat, ms.PageFooter.Align, ms.PageFooter.DistanceFromEdge, ms.PageFooter.ContentPaddingAfter},
	}
	for i, b := range bands {
		s, e := office.ResolveStyle(b.font, base)
		if err == nil {
			err = e
		}
		s.Line = office.CapHeight(s) + 0.65*s.Size
		b.target.Font = s
		b.target.Enabled = b.enabled
		b.target.Even = b.format
		b.target.Odd = b.alt
		if b.alt == "" {
			b.target.Odd = b.format
		}
		b.target.FrontEven = b.target.Even
		b.target.FrontOdd = b.target.Odd
		if b.front != nil {
			b.target.FrontEven = *b.front
		}
		if b.frontAlt != nil {
			b.target.FrontOdd = *b.frontAlt
		}
		b.target.Align = b.align
		b.target.Edge = length(b.edge, base, 0)
		b.target.Clearance = length(b.padding, base, 0)
		if b.enabled {
			if i == 0 {
				if ms.Top != "" {
					b.target.Clearance = max(b.target.Clearance, p.Page.Top-b.target.Edge)
				}
				p.Page.Top = b.target.Edge + b.target.Clearance
			} else {
				if ms.Bottom != "" {
					b.target.Clearance = max(b.target.Clearance, p.Page.Bottom-b.target.Edge)
				}
				p.Page.Bottom = b.target.Edge + b.target.Clearance
			}
		}
	}
	return p, err
}
func parseMultiplier(value string) float64 {
	v, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 1
	}
	return v
}
func officeChapterPosition(value string, page office.Page, base float64) (float64, error) {
	switch strings.ToLower(value) {
	case "top":
		value = "0pt"
	case "center", "middle", "horizon":
		value = "50%"
	case "one-third":
		value = "30%"
	}
	return office.Points(value, base, page.Height-page.Top-page.Bottom)
}
