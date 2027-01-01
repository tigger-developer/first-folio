// ABOUTME: Extends only EPUB contents links and NCX labels at verified destinations.
// ABOUTME: Retains the writer's namespace prefixes and original hierarchy byte for byte.
package manuscript

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"path"
)

func navigationAttr(el xml.StartElement, name string) string {
	for _, a := range el.Attr {
		if a.Name.Local == name {
			return a.Value
		}
	}
	return ""
}

// NCX emits each point's label before its content and any nested points.
// Copy up to the closing text tag only once the destination has been verified.
func attributeNavigation(data []byte, member string, targets map[string]string) ([]byte, error) {
	d := xml.NewDecoder(bytes.NewReader(data))
	ncx := path.Ext(member) == ".ncx"
	seen := make(map[string]bool)
	var out bytes.Buffer
	last := 0
	appendCredit := func(link string, pos int) error {
		key := path.Join(path.Dir(member), link)
		credit, ok := targets[key]
		if !ok {
			return nil
		}
		if seen[key] || pos <= last {
			return fmt.Errorf("ambiguous attribution label for %s", key)
		}
		seen[key] = true
		out.Write(data[last:pos])
		out.WriteByte(' ')
		if err := xml.EscapeText(&out, []byte(credit)); err != nil {
			return err
		}
		last = pos
		return nil
	}
	var href string
	var labels []int
	var toc, inLabel bool
	for {
		pos := int(d.InputOffset())
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch el := tok.(type) {
		case xml.StartElement:
			switch el.Name.Local {
			case "nav":
				toc = !ncx && navigationAttr(el, "type") == "toc"
			case "a":
				if toc {
					href = navigationAttr(el, "href")
				}
			case "navPoint":
				if ncx {
					labels = append(labels, 0)
				}
			case "navLabel":
				inLabel = true
			case "content":
				if len(labels) > 0 {
					if err := appendCredit(navigationAttr(el, "src"), labels[len(labels)-1]); err != nil {
						return nil, err
					}
				}
			}
		case xml.EndElement:
			switch el.Name.Local {
			case "nav":
				toc = false
			case "a":
				if toc {
					if err := appendCredit(href, pos); err != nil {
						return nil, err
					}
					href = ""
				}
			case "text":
				if inLabel && len(labels) > 0 {
					labels[len(labels)-1] = pos
				}
			case "navLabel":
				inLabel = false
			case "navPoint":
				if ncx {
					labels = labels[:len(labels)-1]
				}
			}
		}
	}
	if len(seen) != len(targets) {
		return nil, fmt.Errorf("missing EPUB attribution link")
	}
	out.Write(data[last:])
	return out.Bytes(), nil
}
