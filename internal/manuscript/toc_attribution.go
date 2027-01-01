// ABOUTME: Assigns direct signature names to listed manuscript heading occurrences.
// ABOUTME: Keeps credits out of heading text, numbering and running matter.
package manuscript

import (
	"fmt"
	"io"
	"strings"

	"github.com/tigger-developer/first-folio/internal/office"
)

func contentsCredits(blocks []Block, toc TOCConfig, stderr io.Writer) map[int]string {
	credits := make(map[int]string)
	a := toc.Attribution
	owner, ordinal, count := -1, 0, 0
	for i, b := range blocks {
		switch b.Kind {
		case "part", "chapter", "section":
			ordinal++
			owner, count = -1, 0
			if !b.OmitContents && (b.Kind == "part" && a.Parts && toc.IncludeParts || b.Kind == "chapter" && a.Chapters && toc.IncludeChapters) {
				owner = i
			}
		case "signature":
			if owner < 0 {
				continue
			}
			count++
			switch count {
			case 1:
				name := strings.TrimSpace(b.SignatureName)
				if name != "" {
					credits[owner] = strings.TrimSpace(strings.TrimSpace(a.Prefix) + " " + name)
				}
			case 2:
				delete(credits, owner)
				fmt.Fprintf(stderr, "Warning: heading %d %q has multiple signatures, omitting contents attribution\n", ordinal, blocks[owner].Text)
			}
		}
	}
	return credits
}

// Preserve the native block indices used in EPUB destination IDs.
func epubCredits(doc office.Document, toc TOCConfig, stderr io.Writer) map[int]string {
	if !toc.Attribution.Enabled {
		return nil
	}
	blocks := make([]Block, len(doc.Blocks))
	for i, node := range doc.Blocks {
		switch node.Type {
		case "Header":
			c := node.Content.([]any)
			kind := "section"
			switch c[0].(float64) {
			case 1:
				kind = "part"
			case 2:
				kind = "chapter"
			}
			blocks[i] = Block{Kind: kind, Text: officeInlineText(c[2]), OmitContents: headingUnlisted(c)}
		case "Signature":
			line, _ := node.Content.([]any)
			for j, v := range line {
				n, _ := v.(map[string]any)
				if n["t"] == "LineBreak" {
					line = line[:j]
					break
				}
			}
			blocks[i] = Block{Kind: "signature", SignatureName: officeInlineText(line)}
		}
	}
	return contentsCredits(blocks, toc, stderr)
}

func bylineCSS(ms ManuscriptConfig, roles map[string]office.Style) (string, error) {
	body, err := office.ResolveStyle(ms.Font, 12)
	if err != nil {
		return "", err
	}
	entry, err := office.ResolveStyle(ms.TOC.Font, body.Size)
	if err != nil {
		return "", err
	}
	f := ms.TOC.Attribution.Font
	style, err := office.ResolveStyle(f, entry.Size)
	if err != nil {
		return "", err
	}
	const selector = ".folio-toc-attribution"
	roles[selector] = style
	transform := "none"
	if f.Case == "lower" || f.Case == "upper" {
		transform = f.Case + "case"
	}
	slant := "normal"
	if style.Italic {
		slant = "italic"
	}
	return fmt.Sprintf("\n%s { font-size: %.7gem; font-weight: %s; font-style: %s; font-stretch: %s; letter-spacing: %.7gem; text-transform: %s }\n", selector, style.Size/entry.Size, style.CSSWeight(), slant, f.Stretch, style.Tracking/style.Size, transform), nil
}
