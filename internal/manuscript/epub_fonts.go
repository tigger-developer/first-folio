// ABOUTME: Embeds the title matter and heading faces actually used in a reflowable book.
// ABOUTME: The text family remains under reader control outside those roles.
package manuscript

import (
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/tigger-developer/first-folio/internal/office"
)

func epubDisplayFonts(dir string, roles map[string]office.Style, stderr io.Writer) (string, []string, error) {
	families := map[string]bool{}
	for _, style := range roles {
		families[style.Font.Family] = true
	}
	faces, warnings := office.ResolveDisplayFonts(slices.Sorted(maps.Keys(families)), roles, dir)
	for _, warning := range warnings {
		fmt.Fprintln(stderr, "Warning:", warning)
	}
	var css strings.Builder
	var args []string
	embedded := map[int]bool{}
	for _, selector := range slices.Sorted(maps.Keys(roles)) {
		style := roles[selector]
		matched := false
		for i, face := range faces {
			if !face.Matches(style) {
				continue
			}
			matched = true
			alias := fmt.Sprintf("FolioFace%d", i)
			filename := alias + "." + face.Extension()
			weight, slant := "normal", "normal"
			if style.Bold {
				weight = "bold"
			}
			if w := face.InstanceWeight(); w != 0 {
				weight = fmt.Sprint(w)
			}
			if style.Italic {
				slant = "italic"
			}
			if !embedded[i] {
				file := filepath.Join(dir, filename)
				if err := os.WriteFile(file, face.Raw, 0600); err != nil {
					return "", nil, err
				}
				args = append(args, "--epub-embed-font="+file)
				fmt.Fprintf(&css, "\n@font-face { font-family: %s; src: url('../fonts/%s'); font-weight: %s; font-style: %s }", alias, filename, weight, slant)
				embedded[i] = true
			}
			fmt.Fprintf(&css, "\n%s { font-family: %s; font-weight: %s; font-style: %s }", selector, alias, weight, slant)
			break
		}
		if !matched {
			fmt.Fprintf(stderr, "Warning: EPUB %s uses the reader font because %q (%s, %s) could not be embedded\n", selector, style.Font.Family, style.Font.Weight, style.Font.Style)
		}
	}
	return css.String(), args, nil
}
