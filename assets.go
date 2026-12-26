// ABOUTME: Embeds runtime documentation, presets, and Typst templates in the Go binary.
// ABOUTME: Keeps installed commands independent of the source checkout and environment variables.
package folio

import (
	"embed"
	"path"
)

// Assets contains the runtime files shipped inside the folio executable.
//
//go:embed docs/*.md presets/*.yaml templates/*.typ fonts/iosevka-publish/*
//go:embed fonts/xcharter/LICENSE.txt fonts/xcharter/XCharter-Roman.otf fonts/xcharter/XCharter-Italic.otf
//go:embed fonts/xcharter/XCharter-Bold.otf fonts/xcharter/XCharter-BoldItalic.otf
var Assets embed.FS

// BundledFontPaths lists only font binaries included in the executable.
// The XCharter embed directives deliberately omit Slanted and BoldSlanted.
func BundledFontPaths() ([]string, error) {
	var paths []string
	for _, family := range []struct{ dir, ext string }{
		{"fonts/iosevka-publish", ".ttf"},
		{"fonts/xcharter", ".otf"},
	} {
		entries, err := Assets.ReadDir(family.dir)
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			if !entry.IsDir() && path.Ext(entry.Name()) == family.ext {
				paths = append(paths, path.Join(family.dir, entry.Name()))
			}
		}
	}
	return paths, nil
}
