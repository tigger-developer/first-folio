// ABOUTME: Maps explicit contributor lines to optional typographic roles.
// ABOUTME: Keeps line breaks inside a single signature across output formats.
package manuscript

import (
	"fmt"
	"github.com/tigger-developer/first-folio/internal/office"
	"github.com/tigger-developer/first-folio/internal/source"
	"strings"
)

// inset moves the entire credit from its aligned edge, preserving its centre when centred.
func (s SignatureConfig) inset(distance float64) (left, right float64) {
	switch s.Align {
	case "left":
		return distance, 0
	case "center":
		return distance, distance
	default:
		return 0, distance
	}
}

type signatureRole struct {
	key, style string
	spec       *FontContainer
}

func (s SignatureConfig) lineRoles() [2]signatureRole {
	return [2]signatureRole{{"name", "FolioSignatureName", s.Name}, {"tagline", "FolioSignatureTagline", s.Tagline}}
}

func (s SignatureConfig) typstCredit(nodes []source.Node, format string) (string, error) {
	if s.Name == nil && s.Tagline == nil {
		return source.TypstCredit(nodes, format)
	}
	var out strings.Builder
	roles := s.lineRoles()
	role := roles[0]
	start := 0
	for i := 0; i <= len(nodes); i++ {
		if i < len(nodes) && nodes[i].Type != "LineBreak" {
			continue
		}
		line, err := source.TypstCredit(nodes[start:i], format)
		if err != nil {
			return "", err
		}
		if start > 0 {
			out.WriteString(" \\\n")
		}
		if role.spec != nil {
			fmt.Fprintf(&out, "#folio-credit-%s[%s]", role.key, line)
		} else {
			fmt.Fprintf(&out, "#folio-prose-stretch(casing: %q)[%s]", s.Font.Case, line)
		}
		start = i + 1
		role = roles[1]
	}
	return out.String(), nil
}

func (s SignatureConfig) inlineRoles(content any, epub bool) any {
	nodes, ok := content.([]any)
	if !ok || s.Name == nil && s.Tagline == nil {
		return content
	}
	roles := s.lineRoles()
	role := roles[0]
	var out []any
	start := 0
	for i := 0; i <= len(nodes); i++ {
		if i < len(nodes) {
			node, _ := nodes[i].(map[string]any)
			if node["t"] != "LineBreak" {
				continue
			}
		}
		if role.spec == nil {
			out = append(out, nodes[start:i]...)
		} else {
			attr := office.Attr("", nil, []string{"custom-style", role.style})
			if epub {
				attr = office.Attr("", []string{"folio-credit-" + role.key})
			}
			out = append(out, map[string]any{"t": "Span", "c": []any{attr, nodes[start:i]}})
		}
		if i < len(nodes) {
			out = append(out, nodes[i])
		}
		start = i + 1
		role = roles[1]
	}
	return out
}
