// ABOUTME: Reads manuscript heading directives before format-specific readers discard them.
// ABOUTME: Carries contents membership across conversion without relying on heading ordinals.
package manuscript

import (
	"crypto/sha256"
	"fmt"
	"strings"

	"github.com/tigger-developer/first-folio/internal/source"
)

// A source-unique token survives both Org-to-Markdown and Markdown-to-Typst.
// Decode it only on semantic headings; document text can never collide with it.
func prepareContents(format, text string) (string, string) {
	if !strings.Contains(text, "notoc") && !strings.Contains(text, "unnumbered") && !strings.Contains(text, "layout") {
		return text, ""
	}
	marker := "FolioUnlistedHeading"
	if strings.Contains(text, marker) {
		digest := sha256.Sum256([]byte(text))
		marker = fmt.Sprintf("FolioUnlisted%x", digest)
	}
	lines := source.Lines(text)
	level := 0
	changed := false
	frontmatter := format == "markdown" && len(lines) > 0 && lines[0] == "---"
	fence := ""
	for i, line := range lines {
		if frontmatter {
			if i > 0 && line == "---" {
				frontmatter = false
			}
			continue
		}
		if manuscriptLiteralLine(format, line, &fence) {
			continue
		}
		h := source.Recognize(format, line)
		if h.Kind != "heading" {
			continue
		}
		if h.Level <= level {
			level = 0
		}
		title := strings.TrimSpace(h.Text)
		var marked, unnumbered, layout bool
		for {
			old := title
			var ok bool
			title, ok = stripHeadingDirective(format, title, "notoc", "notoc")
			marked = marked || ok
			if h.Level <= 2 {
				title, ok = stripHeadingDirective(format, title, "unnumbered", "unnumbered")
				unnumbered = unnumbered || ok
			}
			if h.Level == 1 {
				title, ok = stripHeadingDirective(format, title, "layout: chapter", "chapterlayout")
				layout = layout || ok
			}
			if title == old {
				break
			}
		}
		if marked && level == 0 {
			level = h.Level
		}
		if level != 0 || unnumbered || layout {
			token := marker
			if layout {
				token += "Layout"
			}
			if unnumbered {
				token += "Bare"
			}
			if level == 0 {
				token += "Listed"
			}
			changed = true
			lines[i] = line[:h.Level] + " " + token + " " + title
		}
	}
	if !changed {
		return text, ""
	}
	return strings.Join(lines, "\n"), marker
}

func stripHeadingDirective(format, title, comment, tag string) (string, bool) {
	if format == "markdown" {
		t, ok := strings.CutSuffix(title, "<!-- "+comment+" -->")
		return strings.TrimSpace(t), ok
	}
	fields := strings.Fields(title)
	if len(fields) == 0 {
		return title, false
	}
	group := fields[len(fields)-1]
	if !strings.HasPrefix(group, ":") || !strings.HasSuffix(group, ":") || !strings.Contains(group, ":"+tag+":") {
		return title, false
	}
	remaining := strings.ReplaceAll(group, ":"+tag+":", ":")
	title = strings.TrimSpace(strings.TrimSuffix(title, group))
	if remaining != ":" {
		title += " " + remaining
	}
	return title, true
}

func decodeHeadingMarker(text, marker string) (title string, unlisted, unnumbered, layout bool) {
	tail, ok := strings.CutPrefix(text, marker)
	if !ok || marker == "" {
		return text, false, false, false
	}
	tail, layout = strings.CutPrefix(tail, "Layout")
	tail, unnumbered = strings.CutPrefix(tail, "Bare")
	tail, listed := strings.CutPrefix(tail, "Listed")
	unlisted = !listed
	return strings.TrimSpace(tail), unlisted, unnumbered, layout
}

// manuscriptLiteralLine protects examples from heading and privacy directives.
func manuscriptLiteralLine(format, line string, fence *string) bool {
	if format == "markdown" {
		var open byte
		if *fence != "" {
			open = (*fence)[0]
		}
		mark, length, close, delimiter := markdownFenceLine(line, open, len(*fence))
		inside := *fence != ""
		if delimiter {
			if close {
				*fence = ""
			} else {
				*fence = strings.Repeat(string(mark), length)
			}
		}
		return inside || delimiter
	}
	trimmed := strings.ToLower(strings.TrimSpace(line))
	if *fence != "" {
		if trimmed == *fence {
			*fence = ""
		}
		return true
	}
	if strings.HasPrefix(trimmed, "#+begin_") {
		*fence = strings.Replace(strings.Fields(trimmed)[0], "begin_", "end_", 1)
		return true
	}
	return false
}
