// ABOUTME: Loads a bounded local publisher image once for manuscript projections.
// ABOUTME: Retains the validated original bytes and intrinsic aspect ratio.
package manuscript

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	sharedconfig "github.com/tigger-developer/first-folio/internal/config"
)

type publisherAsset struct {
	sharedconfig.PublisherLogo
	WidthPT, HeightPT, BottomOffsetPT float64
	Data                              []byte
	Format                            string
	Width, Height                     float64
}

func readPublisherAsset(dir string, settings sharedconfig.PublisherLogo) (*publisherAsset, error) {
	path := settings.Path
	if !filepath.IsAbs(path) {
		path = filepath.Join(dir, path)
	}
	format := strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
	if format == "jpg" {
		format = "jpeg"
	}
	limit := int64(100 << 20)
	switch format {
	case "svg":
		limit = 10 << 20
	case "jpeg", "png":
	default:
		return nil, fmt.Errorf("unsupported image format %q", format)
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, fmt.Errorf("expected a regular image within the %d byte limit", limit)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("image exceeds byte limit")
	}
	asset := &publisherAsset{PublisherLogo: settings, Data: data, Format: format}
	if format == "svg" {
		asset.Width, asset.Height, err = publisherSVG(data)
		return asset, err
	}
	cfg, detected, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if detected != format {
		return nil, fmt.Errorf("expected %s, detected %s", format, detected)
	}
	if cfg.Width > 32768 || cfg.Height > 32768 || int64(cfg.Width)*int64(cfg.Height) > 100000000 {
		return nil, fmt.Errorf("image dimensions exceed limit")
	}
	if _, _, err = image.Decode(bytes.NewReader(data)); err != nil {
		return nil, err
	}
	asset.Width, asset.Height = float64(cfg.Width), float64(cfg.Height)
	return asset, nil
}

// Only colour functions are needed by static publisher artwork. Disallow
// escaping and indirection so a declaration cannot load an external resource.
func staticSVGStyle(css string) bool {
	css = strings.ToLower(css)
	if strings.ContainsAny(css, "\\@") || strings.Contains(css, "/*") {
		return false
	}
	for _, f := range []string{"rgb(", "rgba(", "hsl(", "hsla("} {
		css = strings.ReplaceAll(css, f, "")
	}
	return !strings.Contains(css, "(")
}
func publisherSVG(data []byte) (float64, float64, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	var width, height float64
	var style strings.Builder
	inStyle := false
	depth := 0
	seen := false
	for count := 0; ; count++ {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return 0, 0, err
		}
		if count >= 100000 {
			return 0, 0, fmt.Errorf("SVG exceeds token limit")
		}
		switch t := token.(type) {
		case xml.Directive:
			return 0, 0, fmt.Errorf("SVG declarations are unsupported")
		case xml.ProcInst:
			if t.Target != "xml" || seen {
				return 0, 0, fmt.Errorf("unsupported SVG processing instruction")
			}
		case xml.CharData:
			if inStyle {
				style.Write(t)
			}
			if depth == 0 && strings.TrimSpace(string(t)) != "" {
				return 0, 0, fmt.Errorf("text outside SVG root")
			}
		case xml.EndElement:
			if t.Name.Local == "style" {
				if !staticSVGStyle(style.String()) {
					return 0, 0, fmt.Errorf("unsafe SVG style")
				}
				inStyle = false
				style.Reset()
			}
			depth--
		case xml.StartElement:
			if inStyle {
				return 0, 0, fmt.Errorf("invalid SVG style content")
			}
			inStyle = t.Name.Local == "style"
			// Inkscape stores document view settings alongside the drawing.
			namedView := depth == 1 && t.Name == (xml.Name{Space: "http://sodipodi.sourceforge.net/DTD/sodipodi-0.dtd", Local: "namedview"})
			if t.Name.Space != "http://www.w3.org/2000/svg" && !namedView {
				return 0, 0, fmt.Errorf("unexpected SVG namespace")
			}
			if depth == 0 {
				if seen || t.Name.Local != "svg" {
					return 0, 0, fmt.Errorf("expected a single SVG root")
				}
				seen = true
				var box string
				for _, a := range t.Attr {
					switch a.Name.Local {
					case "width":
						width, _ = strconv.ParseFloat(strings.TrimSuffix(a.Value, "px"), 64)
					case "height":
						height, _ = strconv.ParseFloat(strings.TrimSuffix(a.Value, "px"), 64)
					case "viewBox":
						box = a.Value
					}
				}
				if box != "" {
					fields := strings.Fields(strings.ReplaceAll(box, ",", " "))
					if len(fields) != 4 {
						return 0, 0, fmt.Errorf("invalid SVG viewBox")
					}
					for i, s := range fields {
						n, e := strconv.ParseFloat(s, 64)
						if e != nil || math.IsNaN(n) || math.IsInf(n, 0) {
							return 0, 0, fmt.Errorf("invalid SVG viewBox")
						}
						if i == 2 {
							width = n
						}
						if i == 3 {
							height = n
						}
					}
				}
			}
			depth++
			switch t.Name.Local {
			case "svg", "g", "defs", "symbol", "use", "path", "rect", "circle", "ellipse", "polygon", "polyline", "line", "title", "desc", "text", "tspan", "linearGradient", "radialGradient", "stop", "clipPath", "mask", "pattern", "marker", "style":
			default:
				if !namedView {
					return 0, 0, fmt.Errorf("unsupported SVG element %s", t.Name.Local)
				}
			}
			for _, a := range t.Attr {
				name := strings.ToLower(a.Name.Local)
				value := strings.ToLower(strings.TrimSpace(a.Value))
				if name == "style" && !staticSVGStyle(value) {
					return 0, 0, fmt.Errorf("unsafe SVG style")
				}
				if strings.HasPrefix(name, "on") || name == "base" || (name == "href" && !strings.HasPrefix(value, "#")) || strings.ContainsAny(value, "\\@") || strings.Contains(value, "/*") {
					return 0, 0, fmt.Errorf("unsupported SVG attribute %s", name)
				}
				for strings.Contains(value, "url(") {
					_, rest, _ := strings.Cut(value, "url(")
					target, after, ok := strings.Cut(rest, ")")
					if !ok || !strings.HasPrefix(strings.Trim(strings.TrimSpace(target), "\"'"), "#") {
						return 0, 0, fmt.Errorf("external SVG reference")
					}
					value = after
				}
			}
		}
	}
	if !seen || width <= 0 || height <= 0 || math.IsInf(width, 0) || math.IsInf(height, 0) || math.IsNaN(width) || math.IsNaN(height) {
		return 0, 0, fmt.Errorf("SVG requires a positive intrinsic aspect ratio")
	}
	return width, height, nil
}
