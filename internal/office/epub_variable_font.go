// ABOUTME: Materializes a selected variable display font as a static EPUB resource.
package office

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

// InstanceWeight is set for a face materialized at an exact weight.
func (f FontFace) InstanceWeight() int {
	if f.instance {
		return f.weight
	}
	return 0
}

func instantiateDisplayFace(dir, source string, style Style, remaining int) (FontFace, error) {
	output, err := os.CreateTemp(dir, "font-instance-*.sfnt")
	if err != nil {
		return FontFace{}, err
	}
	if err = output.Close(); err != nil {
		return FontFace{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	weight := style.effectiveWeight()
	cmd := exec.CommandContext(ctx, "fonttools", "varLib.instancer", "--static", "-o", output.Name(), source, fmt.Sprintf("wght=%d", weight))
	if err = cmd.Run(); err != nil {
		return FontFace{}, fmt.Errorf("fonttools could not generate weight %d: %w", weight, err)
	}
	info, err := os.Stat(output.Name())
	if err != nil {
		return FontFace{}, err
	}
	if info.Size() > officeFontLimit || info.Size() > int64(remaining) {
		return FontFace{}, fmt.Errorf("generated face exceeds embedding budget")
	}
	file, err := os.Open(output.Name())
	if err != nil {
		return FontFace{}, err
	}
	defer file.Close()
	face, err := readDisplayFontInfo(file, info.Size(), true)
	if err != nil {
		return FontFace{}, err
	}
	if face.variable || !face.editable() || face.family != style.Font.Family || face.weight != weight || (face.face&2 != 0) != style.Italic {
		return FontFace{}, fmt.Errorf("generated font does not match the permitted requested face")
	}
	face.instance = true
	face.Raw, err = io.ReadAll(io.LimitReader(file, info.Size()))
	return face, err
}
