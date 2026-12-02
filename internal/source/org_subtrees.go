// ABOUTME: Excludes schema-conforming embedded letter subtrees from Org document modes.
// ABOUTME: Preserves line terminators so later source diagnostics retain their original positions.
package source

import "strings"

// ExcludeOrgLetterSubtrees returns document-mode Org source with embedded letters removed.
// Only an exact letter tag in a level-one heading's terminal tag group starts exclusion.
func ExcludeOrgLetterSubtrees(text string) string {
	var filtered strings.Builder
	filtered.Grow(len(text))
	excluding := false
	for _, physicalLine := range strings.SplitAfter(text, "\n") {
		line, terminator := orgPhysicalLine(physicalLine)
		if isOrgLevelOneHeading(line) {
			excluding = orgHeadingHasTerminalLetterTag(line)
		}
		if excluding {
			filtered.WriteString(terminator)
			continue
		}
		filtered.WriteString(physicalLine)
	}
	return filtered.String()
}

func orgPhysicalLine(physicalLine string) (string, string) {
	if !strings.HasSuffix(physicalLine, "\n") {
		return physicalLine, ""
	}
	line := strings.TrimSuffix(physicalLine, "\n")
	if strings.HasSuffix(line, "\r") {
		return strings.TrimSuffix(line, "\r"), "\r\n"
	}
	return line, "\n"
}

func isOrgLevelOneHeading(line string) bool {
	return len(line) >= 2 && line[0] == '*' && (line[1] == ' ' || line[1] == '\t')
}

func orgHeadingHasTerminalLetterTag(line string) bool {
	fields := strings.Fields(line[1:])
	if len(fields) == 0 {
		return false
	}
	tags := fields[len(fields)-1]
	if len(tags) < 3 || tags[0] != ':' || tags[len(tags)-1] != ':' {
		return false
	}
	hasLetter := false
	for _, tag := range strings.Split(tags[1:len(tags)-1], ":") {
		if tag == "" {
			return false
		}
		if tag == "letter" {
			hasLetter = true
		}
	}
	return hasLetter
}
