// ABOUTME: Publishes reflowable manuscript books from the native prose model.
// ABOUTME: Reuses manuscript heading formatting, local artwork and bounded Pandoc execution.
package manuscript

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	sharedconfig "github.com/tigger-developer/first-folio/internal/config"
	"github.com/tigger-developer/first-folio/internal/office"
	"golang.org/x/text/language"
)

func epubMetadata(meta Metadata, cfg Config, stderr io.Writer) (map[string]any, error) {
	if strings.TrimSpace(meta.Title) == "" {
		return nil, fmt.Errorf("EPUB requires a title")
	}
	lang := meta.Language
	overrideString(&lang, "en", cfg.Language, meta.Language)
	if strings.Contains(lang, "_") {
		return nil, fmt.Errorf("invalid EPUB language %q", lang)
	}
	tag, err := language.Parse(lang)
	if err != nil {
		return nil, fmt.Errorf("invalid EPUB language %q: %w", lang, err)
	}
	id := strings.TrimSpace(meta.Identifier)
	overrideString(&id, strings.TrimSpace(cfg.Identifier), id)
	c := cfg.Folio.Manuscript.Copyright
	if c.ISBN != "" {
		if err := validateISBN13(c.ISBN); err != nil {
			return nil, err
		}
		id = "urn:isbn:" + strings.ReplaceAll(c.ISBN, "-", "")
	}
	if id == "" {
		// A UUIDv8 derived from edition metadata survives source moves and prose edits.
		name := strings.Join([]string{"first-folio/epub", strings.TrimSpace(meta.Title), strings.TrimSpace(meta.Subtitle), strings.TrimSpace(meta.Author), tag.String()}, "\x00")
		digest := sha256.Sum256([]byte(name))
		digest[6] = digest[6]&0x0f | 0x80
		digest[8] = digest[8]&0x3f | 0x80
		id = fmt.Sprintf("urn:uuid:%x-%x-%x-%x-%x", digest[:4], digest[4:6], digest[6:8], digest[8:10], digest[10:16])
		if _, err := fmt.Fprintf(stderr, "Warning: no EPUB identifier or ebook ISBN supplied; using generated identifier %s\n", id); err != nil {
			return nil, err
		}

	}
	rights := meta.Rights
	overrideString(&rights, cfg.Rights, meta.Rights)
	values := map[string]string{"title": meta.Title, "subtitle": meta.Subtitle, "author": meta.Author, "lang": tag.String(), "identifier": id, "publisher": c.Publisher, "rights": rights}
	if _, err := time.Parse("2006-01-02", meta.Date); err == nil {
		values["date"] = meta.Date
	}
	out := map[string]any{}
	for key, v := range values {
		if v != "" {
			out[key] = office.N("MetaString", v)
		}
	}
	return out, nil
}

func publishEPUB(inputs InputSet, opts Options, doc office.Document, meta Metadata, cfg Config, stdout, stderr io.Writer) error {
	md, err := epubMetadata(meta, cfg, stderr)
	if err != nil {
		return err
	}
	if err = office.CheckTarget(inputs.Paths, opts.Output); err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "folio-epub-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	args := []string{"-f", "json", "-t", "epub3", "--epub-title-page=false", "--split-level=2", "--toc-depth=6"}
	var artwork epubArtwork
	if cfg.Folio.Manuscript.TitlePage.Enabled {
		artwork.logo = cfg.Logo
	}
	if cfg.CoverPath != "" {
		cfg.CoverPath = sharedconfig.ExpandPath(cfg.CoverPath)
		ext := strings.ToLower(filepath.Ext(cfg.CoverPath))
		if ext != ".jpeg" && ext != ".jpg" && ext != ".png" {
			return fmt.Errorf("folio.cover-image.path requires a local PNG or JPEG")
		}
		asset, err := readPublisherAsset(filepath.Dir(inputs.Paths[0]), sharedconfig.PublisherLogo{Path: cfg.CoverPath})
		if err != nil {
			return fmt.Errorf("folio.cover-image.path: %w", err)
		}
		artwork.cover = asset
		name := filepath.Join(dir, "cover."+asset.Format)
		if err = os.WriteFile(name, asset.Data, 0600); err != nil {
			return err
		}
		args = append(args, "--epub-cover-image="+name)
	}
	if opts.DryRun {
		printDryRun(stdout, inputs, opts, cfg)
		_, err = fmt.Fprintln(stdout, "output format: epub")
		return err
	}
	displayRoles := map[string]office.Style{}
	credits := epubCredits(doc, cfg.Folio.Manuscript.TOC, stderr)
	projection, neutralNavigation, err := epubProjection(doc, meta, cfg, dir, displayRoles, credits)
	if err != nil {
		return err
	}
	projection.Meta = md
	encoded, err := json.Marshal(projection)
	if err != nil {
		return err
	}
	css := filepath.Join(dir, "manuscript.css")
	styles := "img,svg { max-width: 100%; height: auto } pre { white-space: pre-wrap }"
	styles += "\n.folio-scene-break { text-align: center; margin: 1em 0; text-indent: 0 }"
	ms := cfg.Folio.Manuscript
	if ms.Signature.Align != "" {
		css, err := signatureCSS(ms)
		if err != nil {
			return err
		}
		styles += css
	}
	for _, rule := range []struct {
		selector string
		font     FontConfig
	}{
		{"body", ms.Font}, {".folio-signature", ms.Signature.Font}, {"blockquote", ms.QuotedBlock.Font}, {"pre,code", ms.Mono.Font},
		{"h1,h2,h3,h4,h5,h6", ms.Heading.Font}, {"#folio-title > h1", ms.TitlePage.Title.Font},
		{"#folio-contents > h1", ms.TOC.Heading.Font},
	} {
		switch rule.font.Case {
		case "upper", "lower":
			styles += fmt.Sprintf("\n%s { text-transform: %scase }", rule.selector, rule.font.Case)
		case "as-written":
			styles += fmt.Sprintf("\n%s { text-transform: none }", rule.selector)
		}
	}
	if ms.TOC.Enabled && len(credits) > 0 {
		creditCSS, err := bylineCSS(ms, displayRoles)
		if err != nil {
			return err
		}
		styles += creditCSS
	}
	fontCSS, fontArgs, err := epubDisplayFonts(dir, displayRoles, stderr)
	if err != nil {
		return err
	}
	args = append(args, fontArgs...)
	if err = os.WriteFile(css, []byte(styles+fontCSS), 0600); err != nil {
		return err
	}
	args = append(args, "--css="+css)
	raw, diagnostic, err := office.Pandoc(encoded, args...)
	if err != nil {
		return err
	}
	if msg := strings.TrimSpace(diagnostic); msg != "" {
		if _, err = fmt.Fprintln(stderr, "Warning:", msg); err != nil {
			return err
		}
	}
	alt := cfg.CoverAlt
	if alt == "" {
		alt = "Cover of " + meta.Title
	}
	_, hasDate := md["date"]
	raw, err = finalizeEPUB(raw, alt, hasDate, md["identifier"].(office.Node).Content.(string), artwork, neutralNavigation, credits)
	if err != nil {
		return err
	}
	return writeFileAtomic(opts.Output, raw)
}

func epubSection(id, title string) office.Node {
	return office.N("Header", []any{1, office.Attr(id, []string{"unnumbered", "unlisted"}), office.Text(title)})
}
func epubProjection(doc office.Document, meta Metadata, cfg Config, dir string, displayRoles map[string]office.Style, credits map[int]string) (office.Document, bool, error) {
	// officePlan formats heading inlines on its own AST; retain the native prose
	// blocks for code, tables, quotations and notes without print presentation.
	// Reflowable credits share a reading order regardless of print anchors.
	titlePage := &cfg.Folio.Manuscript.TitlePage
	if titlePage.AuthorBeforeSubtitle {
		titlePage.Author.Align = "group"
		titlePage.Subtitle.Align = "group"
	}
	plan, err := officePlan(doc, meta, cfg)
	if err != nil {
		return doc, false, err
	}
	headings := map[string]office.Node{}
	for _, node := range plan.Document.Blocks {
		if node.Type == "Div" {
			parts := node.Content.([]any)
			blocks, ok := parts[1].([]office.Node)
			if ok && len(blocks) == 1 && blocks[0].Type == "Header" {
				headings[officeBlockRole(node)] = blocks[0]
			}
		}
	}
	firstHeading := -1
	hasMarkedHeading := false
	var entries []office.Node
	ms := cfg.Folio.Manuscript
	for i, node := range doc.Blocks {
		if node.Type == "Signature" || node.Type == "BeforeSignature" {
			class := "folio-before-signature"
			if node.Type == "Signature" {
				class = "folio-signature"
				node.Content = ms.Signature.inlineRoles(node.Content, true)
				for _, role := range ms.Signature.lineRoles() {
					if role.spec != nil && (ms.Signature.LineFamilies[role.key] || ms.Signature.ExplicitFamily) {
						displayRoles[".folio-credit-"+role.key] = plan.Styles[role.style]
					}
				}
				if ms.Signature.ExplicitFamily {
					displayRoles[".folio-signature"] = plan.Styles["FolioSignature"]
				}
			}
			node.Type = "Para"
			doc.Blocks[i] = office.N("Div", []any{office.Attr("", []string{class}), []office.Node{node}})
			continue
		}
		if node.Type == "HorizontalRule" {
			attr := office.Attr("", []string{"folio-scene-break"}, []string{"role", "separator"})
			marker := office.N("Plain", office.Text(ms.SceneBreak.Marker))
			doc.Blocks[i] = office.N("Div", []any{attr, []office.Node{marker}})
			continue
		}
		if node.Type != "Header" {
			continue
		}
		c := node.Content.([]any)
		if firstHeading < 0 {
			firstHeading = i
		}
		level := int(c[0].(float64))
		role := fmt.Sprintf("FolioHeadingLevel%dInstance%d", level, i)
		h := headings[role]
		if h.Type == "" {
			return doc, false, fmt.Errorf("missing manuscript heading %d", i)
		}
		// The print style name has no semantic role in reflowable XHTML.
		hc := h.Content.([]any)
		include := level == 1 && ms.TOC.IncludeParts || level == 2 && ms.TOC.IncludeChapters || level > 2 && ms.TOC.IncludeSections
		if headingUnlisted(hc) {
			include = false
			hasMarkedHeading = true
		}
		var classes []string
		if !include {
			classes = []string{"unlisted"}
		}
		if level == 1 || level == 2 {
			class, tag := "folio-part", "h1"
			if level == 2 {
				class, tag = "folio-chapter", "h2"
			}
			classes = append(classes, class)
			displayRoles[tag+"."+class] = plan.Styles[role]
		}
		hc[1] = office.Attr(fmt.Sprintf("folio-heading-%d", i), classes)
		doc.Blocks[i] = h
		if !include {
			continue
		}
		label := hc[2]
		if credit := credits[i]; ms.TOC.Enabled && credit != "" {
			var copyLabel []any
			switch nodes := label.(type) {
			case []any:
				copyLabel = slices.Clone(nodes)
			case []office.Node:
				for _, n := range nodes {
					copyLabel = append(copyLabel, n)
				}
			default:
				return doc, false, fmt.Errorf("invalid EPUB contents label at %d", i)
			}
			span := office.N("Span", []any{office.Attr("", []string{"folio-toc-attribution"}), office.Text(credit)})
			label = append(copyLabel, office.N("Space", nil), span)
		}
		entries = append(entries, office.N("Para", []office.Node{office.N("Link", []any{office.Attr("", nil), label, []string{fmt.Sprintf("#folio-heading-%d", i), ""}})}))
	}
	neutralNavigation := len(entries) == 0 && hasMarkedHeading
	if len(entries) == 0 {
		id := "folio-body"
		if firstHeading < 0 {
			doc.Blocks = append([]office.Node{office.N("Header", []any{1, office.Attr(id, nil), office.Text("Start of text")})}, doc.Blocks...)
		} else {
			id = fmt.Sprintf("folio-heading-%d", firstHeading)
			attr := doc.Blocks[firstHeading].Content.([]any)[1].([]any)
			attr[0] = id
			// Pandoc needs a listed target to generate the neutral start entry.
			attr[1] = slices.DeleteFunc(attr[1].([]string), func(class string) bool { return class == "unlisted" })
		}
		entries = append(entries, office.N("Para", []office.Node{office.N("Link", []any{office.Attr("", nil), office.Text("Start of text"), []string{"#" + id, ""}})}))
	}
	var title, legal, toc []office.Node
	for _, node := range plan.Document.Blocks {
		if node.Type != "Div" {
			continue
		}
		parts := node.Content.([]any)
		attr, ok := parts[0].([]any)
		if !ok {
			continue
		}
		pairs, ok := attr[2].([][]string)
		if !ok || len(pairs) == 0 {
			continue
		}
		role := pairs[0][1]
		switch role {
		case "FolioTitle":
			displayRoles["#folio-title > h1"] = plan.Styles[role]
			title = append([]office.Node{epubSection("folio-title", ms.TitlePage.Title.Font.Display(meta.Title))}, title...)
		case "FolioAuthor", "FolioSubtitle", "FolioWordcount", "FolioVersion", "FolioDate", "FolioContact":
			blocks := parts[1].([]office.Node)
			style := plan.Styles[role]
			class := "folio-" + strings.ToLower(strings.TrimPrefix(role, "Folio"))
			displayRoles["."+class] = style
			attr := office.Attr("", []string{class})
			switch style.Font.Case {
			case "upper", "lower":
				attr = office.Attr("", []string{class}, []string{"style", "text-transform: " + style.Font.Case + "case"})
			case "as-written":
				attr = office.Attr("", []string{class}, []string{"style", "text-transform: none"})
			}
			blocks = []office.Node{office.N("Div", []any{attr, blocks})}
			title = append(title, blocks...)
		case "FolioBarcode":
			name := filepath.Join(dir, "isbn.svg")
			if err = os.WriteFile(name, plan.Images[role], 0600); err != nil {
				return doc, false, err
			}
			legal = append(legal, office.N("Para", []office.Node{office.N("Image", []any{office.Attr("", nil), office.Text("ISBN barcode"), []string{name, ""}})}))
		case "FolioPublisherLogo":
			name := filepath.Join(dir, "publisher."+cfg.Logo.Format)
			if err = os.WriteFile(name, cfg.Logo.Data, 0600); err != nil {
				return doc, false, err
			}
			logoAttr := office.Attr("", nil, []string{"style", fmt.Sprintf("width: %.3fpt", cfg.Logo.WidthPT)})
			title = append(title, office.N("Para", []office.Node{office.N("Image", []any{logoAttr, office.Text("Publisher logo"), []string{name, ""}})}))
		default:
			if strings.HasPrefix(role, "FolioLegal") {
				legal = append(legal, parts[1].([]office.Node)...)
			}
		}
	}
	if ms.TOC.Enabled && len(entries) > 0 {
		toc = append([]office.Node{epubSection("folio-contents", ms.TOC.Title)}, entries...)
	}
	if len(legal) > 0 {
		legal = append([]office.Node{epubSection("folio-copyright", "Copyright")}, legal...)
	}
	if len(title) > 0 && title[0].Type != "Header" {
		title = append([]office.Node{epubSection("folio-title", "Title page")}, title...)
	}
	front := title
	if ms.Copyright.Position == "after-title" {
		front = append(front, legal...)
	}
	front = append(front, toc...)
	if ms.Copyright.Position != "after-title" {
		front = append(front, legal...)
	}
	doc.Blocks = append(front, doc.Blocks...)
	return doc, neutralNavigation, nil
}

// Stage each permitted local image once so Pandoc never resolves source URLs.
func epubImageLoader(root, staging string) func(string) (string, error) {
	cache := map[string]string{}
	var total int
	return func(name string) (string, error) {
		expanded := sharedconfig.ExpandPath(name)
		if filepath.IsAbs(expanded) && expanded != name {
			absRoot, err := filepath.Abs(root)
			if err != nil {
				return "", err
			}
			expanded, err = filepath.Rel(absRoot, expanded)
			if err != nil {
				return "", err
			}
		}
		name = expanded
		if !filepath.IsLocal(name) || strings.Contains(name, ":") {
			return "", fmt.Errorf("EPUB image requires a source-relative local path")
		}
		base, err := filepath.EvalSymlinks(root)
		if err != nil {
			return "", err
		}
		actual, err := filepath.EvalSymlinks(filepath.Join(base, name))
		if err != nil {
			return "", err
		}
		rel, err := filepath.Rel(base, actual)
		if err != nil || !filepath.IsLocal(rel) {
			return "", fmt.Errorf("EPUB image escapes the manuscript directory")
		}
		if p := cache[actual]; p != "" {
			return p, nil
		}
		a, err := readPublisherAsset(base, sharedconfig.PublisherLogo{Path: rel})
		if err != nil {
			return "", fmt.Errorf("EPUB image %q: %w", name, err)
		}
		total += len(a.Data)
		if total > office.DataLimit {
			return "", fmt.Errorf("EPUB images exceed publication budget")
		}
		p := filepath.Join(staging, fmt.Sprintf("art-%d.%s", len(cache), a.Format))
		if err = os.WriteFile(p, a.Data, 0600); err != nil {
			return "", err
		}
		cache[actual] = p
		return p, nil
	}
}

func signatureCSS(ms ManuscriptConfig) (string, error) {
	body, err := office.ResolveStyle(ms.Font, 12)
	if err != nil {
		return "", err
	}
	s := ms.Signature
	style, err := office.ResolveStyle(s.Font, body.Size)
	if err != nil {
		return "", err
	}
	// Keep percentages relative to the reader's column, independent of print geometry.
	unit := "em"
	if strings.HasSuffix(s.Indent, "%") {
		unit = "%"
	}
	indent, err := office.Points(s.Indent, style.Size, 100)
	if err != nil {
		return "", err
	}
	if unit == "em" {
		indent /= style.Size
	}
	left, right := s.inset(indent)
	before, err := office.Points(s.Before, style.Size, 0)
	if err != nil {
		return "", err
	}
	after, err := office.Points(s.After, style.Size, 0)
	if err != nil {
		return "", err
	}
	slant := "normal"
	if style.Italic {
		slant = "italic"
	}
	var lines strings.Builder
	for _, role := range s.lineRoles() {
		if role.spec == nil {
			continue
		}
		f := role.spec.Font
		child, e := office.ResolveStyle(f, style.Size)
		if e != nil {
			return "", e
		}
		italic := "normal"
		if child.Italic {
			italic = "italic"
		}
		transform := "none"
		if f.Case == "lower" || f.Case == "upper" {
			transform = f.Case + "case"
		}
		fmt.Fprintf(&lines, "\n.folio-credit-%s { font-size: %.7gem; font-weight: %s; font-style: %s; font-stretch: %s; letter-spacing: %.7gem; text-transform: %s }\n", role.key, child.Size/style.Size, child.CSSWeight(), italic, f.Stretch, child.Tracking/child.Size, transform)
	}
	return lines.String() + fmt.Sprintf(`
.folio-signature { break-inside: avoid; text-align: %s; margin: %.7gem %g%s %.7gem %g%s; font-size: %.7gem; font-weight: %s; font-style: %s; font-stretch: %s; letter-spacing: %.7gem }
.folio-signature > p { margin: 0; text-align: inherit; text-indent: 0 }
.folio-before-signature { break-after: avoid }
`, s.Align, before/style.Size, right, unit, after/style.Size, left, unit, style.Size/body.Size, style.CSSWeight(), slant, s.Font.Stretch, style.Tracking/style.Size), nil
}
