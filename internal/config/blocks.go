// ABOUTME: Normalizes manuscript quote geometry within each configuration layer.
// ABOUTME: Keeps the winning spelling for diagnostics without changing user input.
package config

import (
	"fmt"
	"math"
	"strings"
)

const quotePath = "folio.manuscript.quoted-block"

func projectQuotes(layer map[string]any, origins map[string]string) []string {
	raw, _ := (Config{data: layer}).Get("folio.manuscript")
	ms, ok := raw.(map[string]any)
	if !ok {
		return nil
	}
	block, present := ms["quoted-block"]
	q, _ := block.(map[string]any)
	if !present {
		q = map[string]any{}
	}
	var warnings []string
	for _, field := range []struct {
		old, replacement string
		keys             []string
	}{
		{"quote-block-indent", quotePath + ".indent", []string{"indent"}},
		{"quoted-block-spacing", quotePath + ".space-before and " + quotePath + ".space-after", []string{"space-before", "space-after"}},
	} {
		value, legacy := ms[field.old]
		if legacy {
			warnings = append(warnings, "folio.manuscript."+field.old+" is deprecated; use "+field.replacement)
			delete(ms, field.old)
		}
		for _, key := range field.keys {
			if _, nested := q[key]; nested {
				delete(origins, key)
			} else if legacy && q != nil {
				q[key] = value
				origins[key] = "folio.manuscript." + field.old
				ms["quoted-block"] = q
			}
		}
	}
	return warnings
}

func validateBlockSettings(c Config, origins map[string]string) error {
	for _, path := range []string{quotePath, "folio.manuscript.code-block"} {
		if raw, present := c.Get(path); present {
			if _, ok := raw.(map[string]any); !ok {
				return fmt.Errorf("%s must be a mapping", path)
			}
		}
	}
	for _, key := range []string{"indent", "space-before", "space-after"} {
		path := quotePath + "." + key
		raw, present := c.Get(path)
		if !present {
			continue
		}
		s, _ := raw.(string)
		s = strings.TrimSpace(s)
		if !fontSizeRE.MatchString(strings.TrimPrefix(s, "+")) || math.IsInf(numericPart(s), 0) {
			if old := origins[key]; old != "" {
				path = old
			}
			return fmt.Errorf("%s must be a non-negative length in pt, mm, cm, in or em", path)
		}
	}
	return nil
}
