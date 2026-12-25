// ABOUTME: Exercises shared page margin precedence across configuration layers.
// ABOUTME: Checks mode overrides, explicit zero and invalid length rejection.
package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRT100Margins(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "script.yaml"), []byte("folio:\n  margin: 30mm\n  margin-bottom: 12mm\n  manuscript: {margin-left: 4mm}\n  letter: {margin-right: 7mm}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []Mode{ModeLetter, ModeScript, ModeManuscript} {
		load := func(layer map[string]any) (Config, error) {
			return Load(Options{Mode: mode, Home: t.TempDir(), LocalDir: dir, Source: map[string]any{"folio": layer}})
		}
		cfg, err := load(map[string]any{"margin-bottom": "0pt"})
		if err != nil {
			t.Fatal(err)
		}
		if mode == ModeLetter {
			assertValue(t, cfg, "folio.letter.margin-left", "30mm")
			assertValue(t, cfg, "folio.letter.margin-right", "7mm")
			assertValue(t, cfg, "folio.letter.margin-bottom", "0pt")
		}
		if mode == ModeManuscript {
			assertValue(t, cfg, "folio.manuscript.margin", "30mm")
			assertValue(t, cfg, "folio.manuscript.margin-left", "4mm")
			assertValue(t, cfg, "folio.manuscript.margin-bottom", "0pt")
		}
		reset, err := load(map[string]any{"margin": "11mm"})
		if err != nil {
			t.Fatal(err)
		}
		path := marginPaths(mode)[0]
		for _, edge := range edgeKeys {
			if mode == ModeLetter {
				assertValue(t, reset, path+"."+edge, "11mm")
			} else if _, present := reset.Get(path + "." + edge); present {
				t.Errorf("%s retained %s after shorthand reset", mode, edge)
			}
		}
		if _, err := load(map[string]any{"margin-left": "-2pt"}); err == nil {
			t.Errorf("%s accepted negative margin", mode)
		}
	}
}
