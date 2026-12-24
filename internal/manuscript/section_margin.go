// ABOUTME: Resolves manuscript section margins before fixed-page rendering.
// ABOUTME: Keeps chapter-style and flowing part headings on the ordinary page.
package manuscript

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/tigger-developer/first-folio/internal/office"
)

func (ms *ManuscriptConfig) validateSectionMargins() error {
	for _, item := range []struct {
		name  string
		value *string
	}{
		{"title-page", &ms.TitlePage.Margin}, {"copyright", &ms.Copyright.Margin}, {"toc", &ms.TOC.Margin}, {"part", &ms.Part.Margin},
	} {
		raw := *item.value
		if raw == "" {
			continue
		}
		key := "folio.manuscript." + item.name + ".margin"
		if err := validateTypstLength(key, raw, true, false); err != nil {
			return err
		}
		font, err := office.ResolveStyle(ms.Font, 12)
		if err != nil {
			return err
		}
		margin, err := office.Points(raw, font.Size, 0)
		if err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		width, height, err := office.Paper(ms.Page)
		if err != nil {
			return err
		}
		gutter, err := office.Points(ms.Gutter, font.Size, 0)
		if err != nil {
			return err
		}
		if margin*2+gutter >= width || margin*2 >= height {
			return fmt.Errorf("%s leaves no printable area", key)
		}
		*item.value = strconv.FormatFloat(margin, 'f', -1, 64) + "pt"
	}
	return nil
}

// SectionMargin supplies the manuscript fallback to the Typst template.
func (ms ManuscriptConfig) SectionMargin(value string) string {
	if value == "" {
		return ms.Margin
	}
	return value
}

func sectionPoints(value string) *float64 {
	if value == "" {
		return nil
	}
	// validateSectionMargins has converted every supplied length to points.
	n, _ := strconv.ParseFloat(strings.TrimSuffix(value, "pt"), 64)
	return &n
}

func (ms ManuscriptConfig) marginRule(value string) string {
	if isGutterActive(ms.Gutter) {
		return fmt.Sprintf("#set page(margin: (inside: %s + %s, outside: %s, rest: %s))", value, ms.Gutter, value, value)
	}
	return "#set page(margin: " + value + ")"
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
