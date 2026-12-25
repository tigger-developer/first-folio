// ABOUTME: Projects explicit page margins through each public configuration layer.
// ABOUTME: Preserves historical preset dimensions until an author supplies an override.
package config

import (
	"fmt"
	"math"
)

type MarginEdges struct {
	Top    string `yaml:"margin-top"`
	Bottom string `yaml:"margin-bottom"`
	Left   string `yaml:"margin-left"`
	Right  string `yaml:"margin-right"`
}

var edgeKeys = []string{"margin-top", "margin-bottom", "margin-left", "margin-right"}

func marginPaths(mode Mode) []string {
	switch mode {
	case ModeManuscript:
		return []string{"folio.manuscript", "folio.manuscript.title-page", "folio.manuscript.copyright", "folio.manuscript.toc", "folio.manuscript.part"}
	case ModeLetter:
		return []string{"folio.letter"}
	default:
		return []string{"folio"}
	}
}

func projectMargins(base, next map[string]any, mode Mode) {
	paths := marginPaths(mode)
	layer := Config{data: next}
	if mode != ModeScript {
		target := paths[0]
		if _, local := layer.Get(target + ".margin"); !local {
			shared, shorthand := layer.Get("folio.margin")
			if shorthand && mode == ModeManuscript {
				setPath(next, target+".margin", shared)
			}
			for _, key := range edgeKeys {
				if _, specific := layer.Get(target + "." + key); specific {
					continue
				}
				if value, ok := layer.Get("folio." + key); ok {
					setPath(next, target+"."+key, value)
				} else if shorthand && mode == ModeLetter {
					setPath(next, target+"."+key, shared)
				}
			}
		}
	}
	for _, path := range paths {
		shorthand, ok := layer.Get(path + ".margin")
		if !ok {
			continue
		}
		old, _ := (Config{data: base}).Get(path)
		block, _ := old.(map[string]any)
		for _, key := range edgeKeys {
			// A new shorthand replaces all four edges from earlier layers.
			delete(block, key)
			if mode == ModeLetter {
				if _, explicit := layer.Get(path + "." + key); !explicit {
					setPath(next, path+"."+key, shorthand)
				}
			}
		}
	}
}

func validateMargins(data map[string]any, mode Mode) error {
	cfg := Config{data: data}
	for _, path := range marginPaths(mode) {
		for _, key := range edgeKeys {
			name := path + "." + key
			if raw, ok := cfg.Get(name); ok {
				s, _ := raw.(string)
				if !fontSizeRE.MatchString(s) || math.IsInf(numericPart(s), 0) {
					return fmt.Errorf("%s must be a non-negative length in pt, mm, cm, in or em", name)
				}
			}
		}
	}
	return nil
}

func (c Config) ScriptMargins() MarginEdges {
	return MarginEdges{Top: c.String("folio.margin-top", ""), Bottom: c.String("folio.margin-bottom", ""), Left: c.String("folio.margin-left", ""), Right: c.String("folio.margin-right", "")}
}
