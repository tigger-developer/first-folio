// ABOUTME: Reserves standalone manuscript signatures before reader normalization.
// ABOUTME: Retains physical file boundaries and original locations for diagnostics.
package manuscript

import (
	"crypto/sha256"
	"fmt"
	"strings"

	"github.com/tigger-developer/first-folio/internal/source"
)

type signature struct {
	nodes   []source.Node
	inlines int
	attach  bool
}
type signatures map[string]*signature
type creditReader struct {
	source.SignatureReader
	private int
	prefix  string
	credits signatures
}

func (s signatures) prose(text string) string {
	if len(s) == 0 {
		return text
	}
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if s[line] != nil {
			lines[i] = ""
		}
	}
	return strings.Join(lines, "\n")
}

func (s signatures) prepare(inputs InputSet, raws [][]byte) (string, map[string]any, error) {
	// Leave ordinary documents byte-for-byte unchanged on the common path.
	hash := sha256.New()
	possible := false
	for _, raw := range raws {
		hash.Write(raw)
		possible = possible || strings.Contains(string(raw), "::: signature") || inputs.Format == "org" && strings.Contains(strings.ToLower(string(raw)), "_signature")
	}
	r := creditReader{prefix: fmt.Sprintf("FolioCredit%x", hash.Sum(nil)[:16]), credits: s}
	var joined strings.Builder
	for i, raw := range raws {
		text := string(raw)
		if inputs.Format == "org" {
			text = source.ExcludeOrgLetterSubtrees(text)
		}
		processed := text
		if possible {
			var err error
			processed, err = r.file(inputs.Format, inputs.Paths[i], text, i == 0)
			if err != nil {
				return "", nil, err
			}
		}
		if inputs.Format == "org" {
			if i > 0 {
				joined.WriteString("\n\n")
			}
			joined.WriteString(processed + "\n")
		} else {
			raws[i] = []byte(processed)
		}
	}
	if inputs.Format == "org" {
		return joined.String(), nil, nil
	}
	return readConfiguredMarkdown(inputs, raws)
}

func (r *creditReader) file(format, path, text string, first bool) (string, error) {
	md := format == "markdown"
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	start := 0
	if first && md && lines[0] == "---" {
		for i := 1; i < len(lines); i++ {
			if lines[i] == "---" {
				start = i + 1
				break
			}
		}
	}
	fence := ""
	comment, prior := false, false
	div := 0
	for i := start; i < len(lines); i++ {
		line := strings.TrimRight(lines[i], " \t")
		open := md && line == "::: signature" || !md && strings.EqualFold(line, "#+BEGIN_SIGNATURE")
		closeOrg := !md && strings.EqualFold(line, "#+END_SIGNATURE")
		if md && fence == "" && (comment || strings.HasPrefix(strings.TrimSpace(line), "<!--")) {
			comment = !strings.Contains(line, "-->")
			lines[i] = ""
			continue
		}
		if !md && fence == "" && (line == ":PROPERTIES:" || line == ":LOGBOOK:") {
			fence = ":end:"
			continue
		}
		if fence != "" || !open && !closeOrg {
			if manuscriptLiteralLine(format, line, &fence) {
				prior = false
				continue
			}
		}

		h := source.Recognize(format, line)
		if h.Kind == "heading" && (r.private == 0 || h.Level <= r.private) {
			r.private = 0
			if md && strings.Contains(h.Text, "<!-- noexport -->") || !md && strings.Contains(strings.ToLower(h.Text), ":noexport:") {
				r.private = h.Level
			}
			prior = false
		}
		if r.private > 0 {
			if open || closeOrg {
				lines[i] = ""
			}
			continue
		}
		if md && strings.HasPrefix(line, ":::") && (!open || div > 0) {
			if strings.Trim(line, ":") == "" {
				if div > 0 {
					div--
				}
			} else {
				div++
			}
			prior = false
			continue
		}
		if closeOrg {
			return "", fmt.Errorf("%s:%d: unmatched signature end", path, i+1)
		}
		if !open {
			if line != "" {
				prior = h.Kind == "text" && !source.IsThematicBreak(line, format)
			}
			continue
		}
		startLine := i
		credit := &signature{attach: prior}
		initial := r.InlineCount()
		for i++; i < len(lines); i++ {
			value := strings.TrimRight(lines[i], " \t")
			lines[i] = ""
			if md && value == ":::" || !md && strings.EqualFold(value, "#+END_SIGNATURE") {
				break
			}
			var err error
			credit.nodes, err = r.Line(format, value, credit.nodes)
			if err != nil {
				return "", fmt.Errorf("%s:%d: %w", path, i+1, err)
			}
		}
		if len(r.credits) >= 50000 {
			return "", fmt.Errorf("%s:%d: signature block limit exceeded", path, startLine+1)
		}
		if i == len(lines) {
			return "", fmt.Errorf("%s:%d: unclosed signature", path, startLine+1)
		}
		if len(credit.nodes) == 0 {
			return "", fmt.Errorf("%s:%d: empty signature", path, startLine+1)
		}
		token := fmt.Sprintf("%sN%d", r.prefix, len(r.credits))
		credit.inlines = r.InlineCount() - initial
		r.credits[token] = credit
		lines[startLine] = "\n" + token + "\n"
		prior = false
	}
	return strings.Join(lines, "\n"), nil
}

// restore splits only chunks containing allocated standalone paragraphs.
func (s signatures) restore(blocks []Block, format string, style SignatureConfig) ([]Block, error) {
	var result []Block
	seen := map[string]bool{}
	for _, b := range blocks {
		if b.Kind != "raw-typst" || !strings.Contains(b.Text, "FolioCredit") {
			result = append(result, b)
			continue
		}
		parts := strings.Split(b.Text, "\n\n")
		start := 0
		appendRaw := func(end int) {
			if end > start {
				b.Text = strings.Join(parts[start:end], "\n\n")
				result = append(result, b)
				b.ChapterOpening = false
			}
			start = end
		}
		for i, key := range parts {
			c := s[key]
			if c == nil {
				continue
			}
			if seen[key] {
				return nil, fmt.Errorf("duplicate signature in Typst")
			}
			seen[key] = true
			attach := c.attach && i > start
			if attach {
				appendRaw(i - 1)
			}
			appendRaw(i)
			text, err := style.typstCredit(c.nodes, format)
			if err != nil {
				return nil, err
			}
			name := c.nodes
			for i, node := range name {
				if node.Type == "LineBreak" {
					name = name[:i]
					break
				}
			}
			result = append(result, Block{Kind: "signature", SignatureName: officeInlineText(name), Text: text, AttachSignature: attach})
			b.ChapterOpening = false
			start = i + 1
		}
		appendRaw(len(parts))
	}
	if len(seen) != len(s) {
		return nil, fmt.Errorf("missing signature in Typst")
	}
	return result, nil
}
