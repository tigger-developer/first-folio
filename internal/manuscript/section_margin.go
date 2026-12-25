// ABOUTME: Resolves manuscript section margins before fixed-page rendering.
// ABOUTME: Keeps chapter-style and flowing part headings on the ordinary page.
package manuscript

import (
	"fmt"
	"strconv"

	"github.com/tigger-developer/first-folio/internal/config"
	"github.com/tigger-developer/first-folio/internal/office"
)

type SectionMargins struct {
	Margin             string `yaml:"margin"`
	config.MarginEdges `yaml:",inline"`
	Resolved           *office.PageMargins `yaml:"-"`
}

func (ms *ManuscriptConfig) validateSectionMargins() error {
	for _, item := range []struct {
		name string
		m    *SectionMargins
	}{
		{"", &ms.SectionMargins}, {".title-page", &ms.TitlePage.SectionMargins}, {".copyright", &ms.Copyright.SectionMargins}, {".toc", &ms.TOC.SectionMargins}, {".part", &ms.Part.SectionMargins},
	} {
		m := item.m
		if m.MarginEdges == (config.MarginEdges{}) && (item.name == "" || m.Margin == "") {
			continue
		}
		key := "folio.manuscript" + item.name + ".margin"
		font, err := office.ResolveStyle(ms.Font, 12)
		if err != nil {
			return err
		}
		var page office.PageMargins
		if m.Margin == "" && ms.Resolved != nil {
			page = *ms.Resolved
		} else {
			raw := m.Margin
			if raw == "" {
				raw = ms.Margin
			}
			if err = validateTypstLength(key, raw, true, false); err != nil {
				return err
			}
			n, e := office.Points(raw, font.Size, 0)
			if e != nil {
				return fmt.Errorf("%s: %w", key, e)
			}
			page = office.PageMargins{Top: n, Bottom: n, Left: n, Right: n}
		}
		for _, edge := range []struct {
			raw  string
			dest *float64
		}{{m.Top, &page.Top}, {m.Bottom, &page.Bottom}, {m.Left, &page.Left}, {m.Right, &page.Right}} {
			if edge.raw != "" {
				*edge.dest, err = office.Points(edge.raw, font.Size, 0)
				if err != nil {
					return fmt.Errorf("%s: %w", key, err)
				}
			}
		}
		width, height, err := office.Paper(ms.Page)
		if err != nil {
			return err
		}
		gutter, err := office.Points(ms.Gutter, font.Size, 0)
		if err != nil {
			return err
		}
		if page.Left+page.Right+gutter >= width || page.Top+page.Bottom >= height {
			return fmt.Errorf("%s leaves no printable area", key)
		}
		m.Resolved = &page
	}
	return nil
}

func pointLength(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) + "pt" }

// PageMarginSpec returns the Typst margin tuple for a generated page or the running body.
func (ms ManuscriptConfig) PageMarginSpec(m SectionMargins, kind string) string {
	p := m.Resolved
	if p == nil {
		p = ms.Resolved
	}
	top, bottom, left, right := ms.Margin, ms.Margin, ms.Margin, ms.Margin
	if p != nil {
		top, bottom, left, right = pointLength(p.Top), pointLength(p.Bottom), pointLength(p.Left), pointLength(p.Right)
	}
	if kind == "toc" {
		top += " + folio-toc-continuation-padding"
	}
	if kind == "body" {
		band := func(edge, explicit, distance, padding string) string {
			reserve := distance + " + " + padding
			if explicit != "" {
				return "calc.max(" + edge + ", " + reserve + ")"
			}
			return reserve
		}
		if ms.PageHeader.Enabled {
			top = band(top, ms.Top, ms.PageHeader.DistanceFromEdge, ms.PageHeader.ContentPaddingAfter)
		}
		if ms.PageFooter.Enabled != nil && *ms.PageFooter.Enabled {
			bottom = band(bottom, ms.Bottom, ms.PageFooter.DistanceFromEdge, ms.PageFooter.ContentPaddingAfter)
		}
	}
	if isGutterActive(ms.Gutter) {
		return fmt.Sprintf("(top: %s, bottom: %s, inside: %s + %s, outside: %s)", top, bottom, left, ms.Gutter, right)
	}
	return fmt.Sprintf("(top: %s, bottom: %s, left: %s, right: %s)", top, bottom, left, right)
}

func (ms ManuscriptConfig) marginRule(m SectionMargins) string {
	return "#set page(margin: " + ms.PageMarginSpec(m, "section") + ")"
}

func startsPartPage(index int, part HeadingConfig) bool {
	return index == 0 || part.PageBreakBefore || part.BlankPageBefore.TypstDirective() != ""
}

func standalonePart(blocks []Block, index int, ms ManuscriptConfig) bool {
	if blocks[index].ChapterLayout || !startsPartPage(index, ms.Part) {
		return false
	}
	if ms.Part.BlankPageAfter.TypstDirective() != "" || index+1 == len(blocks) {
		return true
	}
	next := blocks[index+1]
	if next.Kind != "chapter" && next.Kind != "part" {
		return false
	}
	heading := ms.Chapter
	if next.Kind == "part" && !next.ChapterLayout {
		heading = ms.Part
	}
	return heading.PageBreakBefore || heading.BlankPageBefore.TypstDirective() != ""
}
