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
	if !strings.Contains(text, "notoc") && !strings.Contains(text, "unnumbered") {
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
		unnumbered := false
		if h.Level <= 2 {
			title, unnumbered = stripUnnumbered(format, title)
		}
		marked := false
		if format == "markdown" {
			const directive = "<!-- notoc -->"
			if strings.HasSuffix(title, directive) {
				title = strings.TrimSpace(strings.TrimSuffix(title, directive))
				marked = true
			}
		} else {
			fields := strings.Fields(title)
			if len(fields) > 0 {
				group := fields[len(fields)-1]
				if strings.HasPrefix(group, ":") && strings.HasSuffix(group, ":") && strings.Contains(group, ":notoc:") {
					remaining := strings.ReplaceAll(group, ":notoc:", ":")
					title = strings.TrimSpace(strings.TrimSuffix(title, group))
					if remaining != ":" {
						title += " " + remaining
					}
					marked = true
				}
			}
		}
		if marked && h.Level <= 2 && !unnumbered {
			title, unnumbered = stripUnnumbered(format, title)
		}
		if marked && level == 0 {
			level = h.Level
		}
		if level != 0 || unnumbered {
			token := marker
			if unnumbered {
				token += "Bare"
				if level != 0 {
					token += "Unlisted"
				}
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

func stripUnnumbered(format, title string) (string, bool) {
	if format == "markdown" {
		t, ok := strings.CutSuffix(title, "<!-- unnumbered -->")
		return strings.TrimSpace(t), ok
	}
	fields := strings.Fields(title)
	if len(fields) == 0 {
		return title, false
	}
	group := fields[len(fields)-1]
	if !strings.HasPrefix(group, ":") || !strings.HasSuffix(group, ":") || !strings.Contains(group, ":unnumbered:") {
		return title, false
	}
	remaining := strings.ReplaceAll(group, ":unnumbered:", ":")
	title = strings.TrimSpace(strings.TrimSuffix(title, group))
	if remaining != ":" {
		title += " " + remaining
	}
	return title, true
}

func decodeHeadingMarker(text, marker string) (title string, unlisted, unnumbered bool) {
	for _, suffix := range []string{"BareUnlisted", "Bare", ""} {
		if tail, ok := strings.CutPrefix(text, marker+suffix); ok {
			return strings.TrimSpace(tail), suffix != "Bare", suffix != ""
		}
	}
	return text, false, false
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
