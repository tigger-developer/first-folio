// ABOUTME: Adapts canonical manuscript content directly into structured office output.
// ABOUTME: Reuses manuscript source/configuration and heading semantics before any Typst rendering.
package manuscript

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tigger-developer/first-folio/internal/office"
	nativesource "github.com/tigger-developer/first-folio/internal/source"
)

func runOffice(inputs InputSet, opts Options, stdout, stderr io.Writer) error {
	raws, err := office.ReadSources(inputs.Paths)
	if err != nil {
		return err
	}
	credits := signatures{}
	text, source, err := credits.prepare(inputs, raws)
	if err != nil {
		return err
	}
	cfg, err := loadConfigWithSource(filepath.Dir(inputs.Paths[0]), opts, source)
	if err != nil {
		return err
	}
	if len(credits) == 0 {
		cfg.Folio.Manuscript.Signature = SignatureConfig{}
	}
	for _, warning := range cfg.Warnings {
		if _, err = fmt.Fprintln(stderr, "Warning:", warning); err != nil {
			return err
		}
	}
	var imageSource func(string) (string, error)
	if strings.EqualFold(filepath.Ext(opts.Output), ".epub") {
		dir, err := os.MkdirTemp("", "folio-epub-media-*")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dir)
		imageSource = epubImageLoader(filepath.Dir(inputs.Paths[0]), dir)
	}
	doc, meta, err := parseOfficeCredits(inputs.Format, text, imageSource, credits)
	if err != nil {
		return err
	}
	publicationDateProvided := meta.Date != "" || opts.Date != "" || cfg.Date != ""
	applyMetadataOverrides(&meta, opts, cfg)
	if err = applyAutomaticWordCount(inputs.Format, credits.prose(text), &meta, cfg); err != nil {
		return err
	}
	if strings.EqualFold(filepath.Ext(opts.Output), ".epub") {
		if !publicationDateProvided {
			meta.Date = ""
		}
		return publishEPUB(inputs, opts, doc, meta, cfg, stdout, stderr)
	}
	if err := checkLogoFit(meta, cfg, true); err != nil {
		return err
	}
	format := strings.ToLower(strings.TrimPrefix(filepath.Ext(opts.Output), "."))
	if opts.DryRun {
		printDryRun(stdout, inputs, opts, cfg)
		_, err = fmt.Fprintln(stdout, "output format:", format)
		return err
	}
	if err = office.CheckTarget(inputs.Paths, opts.Output); err != nil {
		return err
	}
	sidecar := ""
	var svg []byte
	c := cfg.Folio.Manuscript.Copyright
	if c.Enabled && c.ISBN != "" && (c.ISBNBarcode == "file" || c.ISBNBarcode == "render-and-file") {
		sidecar = strings.TrimSuffix(opts.Output, filepath.Ext(opts.Output)) + ".barcode.svg"
		if err = office.CheckTarget(inputs.Paths, sidecar); err != nil {
			return err
		}
		value, e := renderEAN13SVG(c.ISBN)
		if e != nil {
			return e
		}
		svg = []byte(value)
	}
	plan, err := officePlan(doc, meta, cfg)
	if err != nil {
		return err
	}
	raw, warnings, err := plan.Export(format)
	if err != nil {
		return err
	}
	if format == "docx" && !opts.PreserveFootnotes {
		raw, _, err = office.ConvertAttributedFootnotes(raw, time.Now().UTC())
		if err != nil {
			return err
		}
	}
	for _, warning := range warnings {
		if _, err = fmt.Fprintln(stderr, "Warning:", warning); err != nil {
			return err
		}
	}
	return office.PublishManuscript(opts.Output, raw, sidecar, svg)
}

func parseOffice(format, text string, imageSource func(string) (string, error)) (office.Document, Metadata, error) {
	return parseOfficeCredits(format, text, imageSource, nil)
}
func parseOfficeCredits(format, text string, imageSource func(string) (string, error), credits signatures) (office.Document, Metadata, error) {
	if format == "org" {
		text = nativesource.ExcludeOrgLetterSubtrees(text)
	}
	var meta Metadata
	var err error
	if format == "org" {
		meta = parseOrgMetadataBlock(text)
		text = removeOrgPrivateSections(text)
	}
	if format == "markdown" {
		text, err = parseMarkdownFrontmatter(&meta, text)
		if err != nil {
			return office.Document{}, meta, err
		}
		if err = rejectUnsupportedMarkdown(text); err != nil {
			return office.Document{}, meta, err
		}
		text = promoteStandaloneMarkdownCodeSpans(removeMarkdownPrivateSections(text))
	}
	text, marker := prepareContents(format, text)
	reserved := 0
	for _, c := range credits {
		reserved += c.inlines - 1
	} // One Str per token is counted by the reader.
	blocks, err := nativesource.ProseWithCredits(format, text, imageSource, reserved)
	if err != nil {
		return office.Document{}, meta, err
	}
	if marker != "" {
		for _, b := range blocks {
			if b.Type != "Header" {
				continue
			}
			h := b.Content.([]any)
			spans := h[2].([]nativesource.Node)
			if len(spans) == 0 || spans[0].Type != "Str" {
				continue
			}
			first := spans[0].Content.(string)
			if !strings.HasPrefix(first, marker) {
				continue
			}
			rest, unlisted, unnumbered, layout := decodeHeadingMarker(first, marker)
			if rest == "" {
				h[2] = spans[1:]
			} else {
				spans[0].Content = rest
			}
			var classes []string
			if unlisted {
				classes = append(classes, "unlisted")
			}
			if unnumbered {
				classes = append(classes, "folio-unnumbered")
			}
			if layout {
				classes = append(classes, "folio-chapter-layout")
			}
			h[1] = office.Attr("", classes)
		}
	}
	roles := map[int]string{}
	seen := map[string]bool{}
	if len(credits) > 0 {
		for i, b := range blocks {
			if b.Type != "Para" && b.Type != "Plain" {
				continue
			}
			nodes, ok := b.Content.([]nativesource.Node)
			if !ok || len(nodes) != 1 || nodes[0].Type != "Str" {
				continue
			}
			key := nodes[0].Content.(string)
			c := credits[key]
			if c == nil {
				continue
			}
			if seen[key] {
				return office.Document{}, meta, fmt.Errorf("duplicate signature")
			}
			seen[key] = true
			blocks[i].Content = c.nodes
			roles[i] = "Signature"
			if i > 0 && c.attach && roles[i-1] == "" && (blocks[i-1].Type == "Para" || blocks[i-1].Type == "Plain") {
				roles[i-1] = "BeforeSignature"
			}
		}
		if len(seen) != len(credits) {
			return office.Document{}, meta, fmt.Errorf("missing signature in manuscript")
		}
	}
	raw, err := json.Marshal(office.Document{API: []int{1, 23, 1, 1}, Meta: map[string]any{}, Blocks: blocks})
	if err != nil {
		return office.Document{}, meta, err
	}
	var doc office.Document
	if imageSource != nil {
		if len(raw) > office.DataLimit {
			return office.Document{}, meta, fmt.Errorf("EPUB source exceeds byte limit")
		}
		err = json.Unmarshal(raw, &doc)
	} else {
		doc, err = office.Decode(raw)
	}
	if err == nil {
		for i, role := range roles {
			doc.Blocks[i].Type = role
		}
	}
	return doc, meta, err
}

func officePlan(doc office.Document, meta Metadata, cfg Config) (office.Prose, error) {
	plan, err := officeLayout(cfg)
	if err != nil {
		return plan, err
	}
	plan.Document = doc
	plan.Metadata = map[string]string{"title": meta.Title, "author": meta.Author}
	plan.Document.Meta = map[string]any{"title": office.N("MetaString", meta.Title), "author": office.N("MetaString", meta.Author)}
	var blocks []office.Node
	part, chapter := 0, 0
	parentUnnumbered := false
	firstBodyHeading := true
	previousChapter := false
	headingFields := map[string]string{}
	seeded := map[string]bool{}
	for i, node := range doc.Blocks {
		role := "FolioBody"
		switch node.Type {
		case "Header":
			c, ok := node.Content.([]any)
			if !ok || len(c) != 3 {
				return plan, fmt.Errorf("invalid Pandoc heading")
			}
			level, ok := c[0].(float64)
			if !ok {
				return plan, fmt.Errorf("invalid Pandoc heading level")
			}
			name := officeInlineText(c[2])
			heading := Block{Text: name, Name: name, Level: int(level), Unnumbered: headingHasClass(c, "folio-unnumbered")}
			hc := cfg.Folio.Manuscript.Chapter
			if level == 1 {
				parentUnnumbered = heading.Unnumbered
				if !heading.Unnumbered {
					part++
				}
				if cfg.Folio.Manuscript.Chapter.NumberReset == "per-part" {
					chapter = 0
				}
				heading.Kind = "part"
				heading.Number = part
				heading.Name, heading.SourceNumber, heading.SourceSeparator = splitHeadingPrefix(name, partPrefixRE)
				hc = cfg.Folio.Manuscript.Part
			}
			if level == 2 {
				if !heading.Unnumbered {
					chapter++
				}
				heading.Kind = "chapter"
				heading.Number = chapter
				heading.Name, heading.SourceNumber, heading.SourceSeparator = splitHeadingPrefix(name, chapterPrefixRE)
			}
			if level <= 2 {
				parts := composeHeadingParts(heading, hc)
				if level == 2 {
					parentNumber := part
					if parentUnnumbered {
						parentNumber = -1
					}
					parts = composeChapterHeadingParts(heading, hc, parentNumber)
				}
				c[2] = officeHeadingInlines(c[2], heading, parts, hc)
				kind := "chapter"
				if level == 1 {
					kind = "part"
					for _, suffix := range []string{"", "-number", "-prefix", "-full"} {
						headingFields["chapter"+suffix] = ""
					}
				}
				values := map[string]string{kind: parts.Name, kind + "-number": parts.Number, kind + "-prefix": parts.Prefix, kind + "-full": parts.Full}
				for key, value := range values {
					headingFields[key] = value
					if !seeded[kind] {
						plan.Metadata[key] = value
					}
				}
				seeded[kind] = true
			}
			chapterLayout := level == 2 || level == 1 && headingHasClass(c, "folio-chapter-layout")
			if chapterLayout {
				hc = cfg.Folio.Manuscript.Chapter
			}
			role = fmt.Sprintf("FolioHeadingLevel%dInstance%d", int(level), i)
			style := plan.Styles["FolioHeading"]
			if level <= 2 {
				style.Align = hc.Align
			} else {
				// Local sections use the existing left-aligned 1.2em/0.4em spacing.
				style.Before = 1.2 * plan.Styles["FolioBody"].Size
				style.After = 0.4 * plan.Styles["FolioBody"].Size
			}
			boundary := office.Boundary{Before: string(hc.BlankPageBefore), After: string(hc.BlankPageAfter), Break: hc.PageBreakBefore, Body: level <= 2, NumberFormat: cfg.Folio.Manuscript.PageNumbering.BodyFormat, Reset: (firstBodyHeading && cfg.Folio.Manuscript.PageNumbering.BodyReset != "never")}
			boundary.SkipHeader = hc.SkipHeader
			boundary.SkipFooter = hc.SkipFooter
			if level == 1 && !chapterLayout && officePartOwnPage(doc.Blocks, i, cfg.Folio.Manuscript) {
				if startsPartPage(i, hc) {
					boundary.Margin = hc.Resolved
				}
				boundary.Vertical = hc.VerticalAlign
				if hc.VerticalAlign != "" && hc.VerticalAlign != "top" {
					plan.Placements[role] = office.Placement{Vertical: hc.VerticalAlign, Horizontal: hc.Align, Group: role}
				}
			}
			if chapterLayout {
				style.Before, err = officeChapterPosition(hc.Position, plan.Page, plan.Styles["FolioBody"].Size)
				if err != nil {
					return plan, err
				}
				style.After, err = office.Points(hc.SpaceAfter, style.Size, 0)
				if err != nil {
					return plan, err
				}
			}
			plan.Anchors[fmt.Sprintf("folio-heading-%d", i)] = role
			plan.Styles[role] = style
			if level <= 2 {
				firstBodyHeading = false
				boundary.Fields = map[string]string{}
				for key, value := range headingFields {
					boundary.Fields[key] = value
				}
				plan.Boundaries[role] = boundary
				plan.Ends[role] = office.Boundary{Before: boundary.After}
			}
			var classes []string
			if headingUnlisted(c) {
				classes = []string{"unlisted"}
			}
			c[1] = office.Attr(fmt.Sprintf("folio-heading-%d", i), classes, []string{"custom-style", role})
			node.Content = c
			// Pandoc custom paragraph styles are carried by a Div around the heading.
			blocks = append(blocks, office.N("Div", []any{office.Attr("", nil, []string{"custom-style", role}), []office.Node{node}}))
			previousChapter = chapterLayout
			continue
		case "HorizontalRule":
			blocks = append(blocks, office.Paragraph("FolioScene", office.Text(cfg.Folio.Manuscript.SceneBreak.Marker)))
			previousChapter = false
			continue
		case "Signature":
			role = "FolioSignature"
			node.Content = cfg.Folio.Manuscript.Signature.inlineRoles(node.Content, false)
			node.Type = "Para"
		case "Para", "Plain", "BeforeSignature":
			if previousChapter {
				role = "FolioOpening"
			}
			if node.Type == "BeforeSignature" {
				style := plan.Styles[role]
				style.KeepNext = true
				role += "BeforeSignature"
				plan.Styles[role] = style
				node.Type = "Para"
			}
		case "CodeBlock":
			role = "FolioCode"
			c, ok := node.Content.([]any)
			if !ok || len(c) != 2 {
				return plan, fmt.Errorf("invalid Pandoc code block")
			}
			text, ok := c[1].(string)
			if !ok {
				return plan, fmt.Errorf("invalid Pandoc code text")
			}
			blocks = append(blocks, office.Paragraph(role, officeTextLines(text)))
			previousChapter = false
			continue
		case "BlockQuote":
			blocks = append(blocks, officeQuote(&plan, node)...)
			previousChapter = false
			continue
		}
		previousChapter = false
		blocks = append(blocks, office.N("Div", []any{office.Attr("", nil, []string{"custom-style", role}), []office.Node{node}}))
	}
	plan.Document.Blocks = blocks
	if err = officeGeneratedMatter(&plan, meta, cfg); err != nil {
		return plan, err
	}
	return plan, nil
}

// Office uses paragraph styles. Only the outside paragraphs of a
// multi-paragraph quotation receive the extra block clearance.
func officeQuote(plan *office.Prose, node office.Node) []office.Node {
	wrap := func(role string, children any) office.Node {
		return office.N("Div", []any{office.Attr("", nil, []string{"custom-style", role}), children})
	}
	children, ok := node.Content.([]any)
	if !ok || len(children) < 2 {
		return []office.Node{wrap("FolioQuote", node.Content)}
	}
	out := make([]office.Node, 0, len(children))
	for i, child := range children {
		style := plan.Styles["FolioQuote"]
		role := "FolioQuoteMiddle"
		if i > 0 {
			style.Before = 0
		} else {
			role = "FolioQuoteFirst"
		}
		if i < len(children)-1 {
			style.After = plan.Styles["FolioBody"].After
		} else {
			role = "FolioQuoteLast"
		}
		plan.Styles[role] = style
		out = append(out, wrap(role, []any{child}))
	}
	return out
}

func headingUnlisted(h []any) bool { return headingHasClass(h, "unlisted") }
func headingHasClass(h []any, class string) bool {
	attr := h[1].([]any)
	switch classes := attr[1].(type) {
	case []any:
		for _, c := range classes {
			if c == class {
				return true
			}
		}
	case []string:
		for _, c := range classes {
			if c == class {
				return true
			}
		}
	}
	return false
}

func officeInlineText(value any) string {
	raw, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return ""
	}
	var b strings.Builder
	var visit func(any)
	visit = func(v any) {
		switch n := v.(type) {
		case []any:
			for _, x := range n {
				visit(x)
			}
		case map[string]any:
			kind, _ := n["t"].(string)
			switch kind {
			case "Str":
				if s, ok := n["c"].(string); ok {
					b.WriteString(s)
				}
			case "Space", "SoftBreak", "LineBreak":
				b.WriteByte(' ')
			case "Code":
				if c, ok := n["c"].([]any); ok && len(c) == 2 {
					fmt.Fprint(&b, c[1])
				}
			default:
				visit(n["c"])
			}
		}
	}
	visit(v)
	return b.String()
}
