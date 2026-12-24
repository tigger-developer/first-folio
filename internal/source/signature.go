// ABOUTME: Reads bounded manuscript credits as independent inline lines.
// ABOUTME: Checks link destinations before projecting into any output format.
package source

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var forbiddenCredit = regexp.MustCompile("(?i)^(:::|~~~|```|#\\+|<!--|<script\\b|#(?:let|show|set|include|import|read|eval)\\b|@@|\\{=)|(?:^|[^\\\\])(?:!\\[|\\[(?:fn:|\\^)|\\{=)")

// SignatureReader keeps a single inline budget across all credits in a book.
type SignatureReader struct{ p parser }

// Line appends a visible credit line, separating it from previous lines once.
func (r *SignatureReader) Line(format, line string, prior []Node) ([]Node, error) {
	line = strings.Trim(line, " \t")
	n := len(line) - len(strings.TrimRight(line, "\\"))
	if format == "markdown" && n%2 == 1 {
		line = line[:len(line)-1]
	}
	if format == "org" && n%4 == 2 {
		line = line[:len(line)-2]
	}
	line = strings.TrimRight(line, " \t")
	if line == "" {
		return prior, nil
	}
	kind := Recognize(format, line).Kind
	if (kind != "text" && !(kind == "list" && regexpInitial.MatchString(line))) || IsThematicBreak(line, format) || forbiddenCredit.MatchString(line) {
		return nil, fmt.Errorf("expected inline prose in signature")
	}
	r.p.format = format
	r.p.signature = true
	if len(prior) > 0 {
		if err := r.p.addInline(&prior, node("LineBreak", nil)); err != nil {
			return nil, err
		}
	}
	nodes, err := r.p.inline(line, 0)
	if err != nil || !safeCredit(nodes, false) {
		return nil, fmt.Errorf("invalid signature content or link (absolute HTTP or HTTPS required)")
	}
	return append(prior, nodes...), nil
}

// InlineCount includes nested spans and the explicit breaks between lines.
func (r *SignatureReader) InlineCount() int { return r.p.inlines }

// A name starting with an initial is ordinary signature text.
var regexpInitial = regexp.MustCompile("^[A-Za-z]\\. ")

func safeCredit(nodes []Node, linked bool) bool {
	for _, n := range nodes {
		switch n.Type {
		case "Link":
			parts := n.Content.([]any)
			target := parts[2].([]string)[0]
			u, err := url.Parse(target)
			if linked || err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") || strings.ContainsAny(target, " \t\\") || !safeCredit(parts[1].([]Node), true) {
				return false
			}
		case "Emph", "Strong", "Strikeout", "Underline":
			if !safeCredit(n.Content.([]Node), linked) {
				return false
			}
		case "Str", "Code":
		default:
			return false
		}
	}
	return true
}
