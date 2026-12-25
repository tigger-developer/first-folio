// ABOUTME: Validates and projects manuscript contents typography for Typst.
// ABOUTME: Uses authored heading components without parsing rendered numbers.
package manuscript

import (
	"fmt"
	"regexp"
	"strings"
)

var tocColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func (t *TOCConfig) validateDisplay() error {
	if l := t.Leader; l != nil {
		if l.Size == "" {
			l.Size = "1em"
		}
		if l.Spacing == "" {
			l.Spacing = "0.15em"
		}
		if err := validateTypstLength("folio.manuscript.toc.leader.size", l.Size, false, false); err != nil {
			return err
		}
		if err := validateTypstLength("folio.manuscript.toc.leader.spacing", l.Spacing, true, false); err != nil {
			return err
		}
		if l.Color != "" && !tocColor.MatchString(l.Color) {
			return fmt.Errorf("folio.manuscript.toc.leader.color must be a quoted #RRGGBB colour")
		}
	}
	if c := t.ChapterNumber; c != nil {
		if c.Align == "" {
			c.Align = "right"
		}
		if c.Align != "right" && c.Align != "left" {
			return fmt.Errorf("folio.manuscript.toc.chapter-number.align must be right or left")
		}
		if c.Indent != "" {
			if err := validateTypstLength("folio.manuscript.toc.chapter-number.indent", c.Indent, true, false); err != nil {
				return err
			}
		}
		if c.Gap == "" {
			c.Gap = "0.5em"
		}
		return validateTypstLength("folio.manuscript.toc.chapter-number.gap", c.Gap, true, false)
	}
	return nil
}

func tocChapterUpdate(h HeadingParts, c HeadingConfig, hidden bool) string {
	if hidden || h.Number == "" || h.Name == "" || c.ShowNumber == nil || !*c.ShowNumber || c.ShowName != nil && !*c.ShowName {
		return "#folio-toc-chapter.update(none)"
	}
	label := strings.TrimRight(h.Prefix+h.Number+c.Separator, " \t")
	return fmt.Sprintf("#folio-toc-chapter.update((label: [%s], title: [%s]))", escapeTypstEnumPrefix(caseTransform(label, c.CaseTransform)), escapeTypstEnumPrefix(caseTransform(h.Name+c.Suffix, c.CaseTransform)))
}
