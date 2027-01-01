// ABOUTME: Validates bounded EPUB members and local publication links before publication.
// ABOUTME: Preserves Pandoc's XML prefixes while applying the selected cover description.
package manuscript

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"github.com/tigger-developer/first-folio/internal/office"
	"html"
	"io"
	"net/url"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// Remove writer defaults for optional metadata that Folio cannot substantiate.
var epubAssumedMetadata = regexp.MustCompile(`(?m)^\s*<meta property="schema:(?:accessibilityHazard|accessibilityFeature)">(?:none|alternativeText)</meta>\s*$`)
var epubGeneratedDate = regexp.MustCompile(`(?m)^\s*<dc:date(?: [^>]*)?>[^<]*</dc:date>\s*$`)
var epubAlt = regexp.MustCompile(`\s+alt="[^"]*"`)

type epubArtwork struct{ cover, logo *publisherAsset }

func verifyArtworkMember(r *zip.Reader, member, ref string, asset *publisherAsset) bool {
	file, err := r.Open(path.Join(path.Dir(member), ref))
	if err != nil {
		return false
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, int64(len(asset.Data))+1))
	return err == nil && bytes.Equal(data, asset.Data)
}

func finalizeEPUB(raw []byte, alt string, hasDate bool, identifier string, artwork epubArtwork, neutralNavigation bool, credits map[int]string) ([]byte, error) {
	r, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, err
	}
	if len(r.File) == 0 || len(r.File) > 4096 || r.File[0].Name != "mimetype" || r.File[0].Method != zip.Store {
		return nil, fmt.Errorf("invalid EPUB archive")
	}
	members := map[string]bool{}
	anchors := map[string]bool{}
	var refs []string
	var expanded uint64
	for _, f := range r.File {
		if f.UncompressedSize64 > office.DataLimit || expanded > 256<<20-f.UncompressedSize64 {
			return nil, fmt.Errorf("EPUB exceeds expanded limit")
		}
		expanded += f.UncompressedSize64
	}
	if err := verifyEPUBIdentity(r, identifier); err != nil {
		return nil, err
	}
	byID, targets := map[string]string{}, map[string]string{}
	for i, name := range credits {
		byID[fmt.Sprintf("folio-heading-%d", i)] = name
	}
	back, landmarks, err := epubNavigation(r, byID, targets)
	if err != nil {
		return nil, err
	}
	if len(byID) != len(targets) {
		return nil, fmt.Errorf("missing EPUB attribution destination")
	}
	coverFound, logoFound := artwork.cover == nil, artwork.logo == nil
	var dst bytes.Buffer
	writer := zip.NewWriter(&dst)
	var total uint64
	for _, f := range r.File {
		if members[f.Name] || path.Clean(f.Name) != f.Name || strings.HasPrefix(f.Name, "/") || strings.HasPrefix(f.Name, "../") || f.UncompressedSize64 > office.DataLimit {
			return nil, fmt.Errorf("invalid EPUB member %q", f.Name)
		}
		total += f.UncompressedSize64
		if total > 256<<20 {
			return nil, fmt.Errorf("EPUB exceeds expanded limit")
		}
		members[f.Name] = true
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(io.LimitReader(rc, int64(f.UncompressedSize64)+1))
		rc.Close()
		if err != nil {
			return nil, err
		}
		if f.Name == "mimetype" && string(data) != "application/epub+zip" {
			return nil, fmt.Errorf("incorrect EPUB media type")
		}
		if path.Ext(f.Name) == ".opf" {
			data = epubAssumedMetadata.ReplaceAll(data, nil)
			if !hasDate {
				data = epubGeneratedDate.ReplaceAll(data, nil)
			}
		}
		if len(targets) > 0 && (path.Base(f.Name) == "nav.xhtml" || path.Ext(f.Name) == ".ncx") {
			data, err = attributeNavigation(data, f.Name, targets)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", f.Name, err)
			}
		}
		if neutralNavigation && (path.Base(f.Name) == "nav.xhtml" || path.Ext(f.Name) == ".ncx") {
			data, err = neutralContentsLabel(data, path.Ext(f.Name) == ".ncx")
			if err != nil {
				return nil, fmt.Errorf("%s: %w", f.Name, err)
			}
		}
		switch path.Ext(f.Name) {
		case ".xml", ".opf", ".ncx", ".xhtml":
			dec := xml.NewDecoder(bytes.NewReader(data))
			var edited bytes.Buffer
			last := 0
			noteBack := ""
			for {
				start := int(dec.InputOffset())
				tok, e := dec.Token()
				if e == io.EOF {
					break
				}
				if e != nil {
					return nil, fmt.Errorf("%s: %w", f.Name, e)
				}
				if end, ok := tok.(xml.EndElement); ok {
					if end.Name.Local == "aside" && noteBack != "" {
						edited.Write(data[last:start])
						fmt.Fprintf(&edited, "<p><a role=\"doc-backlink\" href=\"%s\">Return to text</a></p>", html.EscapeString(noteBack))
						last = start
						noteBack = ""
					}
					if end.Name.Local == "body" && path.Base(f.Name) == "nav.xhtml" && !bytes.Contains(data, []byte("epub:type=\"landmarks\"")) {
						edited.Write(data[last:start])
						edited.WriteString("<nav epub:type=\"landmarks\" hidden=\"hidden\"><h2>Landmarks</h2><ol>")
						for _, v := range []struct{ id, title string }{{"cover", "Cover"}, {"titlepage", "Title page"}, {"toc", "Contents"}, {"bodymatter", "Start of text"}} {
							if dest := landmarks[v.id]; dest != "" {
								fmt.Fprintf(&edited, "<li><a epub:type=\"%s\" href=\"%s\">%s</a></li>", v.id, html.EscapeString(epubRelative(f.Name, dest)), v.title)
							}
						}
						edited.WriteString("</ol></nav>")
						last = start
					}
				}
				el, ok := tok.(xml.StartElement)
				if !ok {
					continue
				}
				if (!coverFound && el.Name.Local == "item") || (!logoFound && el.Name.Local == "img") {
					attrs := map[string]string{}
					for _, a := range el.Attr {
						attrs[a.Name.Local] = a.Value
					}
					if el.Name.Local == "item" && strings.Contains(" "+attrs["properties"]+" ", " cover-image ") {
						coverFound = verifyArtworkMember(r, f.Name, attrs["href"], artwork.cover)
					}
					if el.Name.Local == "img" && attrs["alt"] == "Publisher logo" {
						logoFound = verifyArtworkMember(r, f.Name, attrs["src"], artwork.logo)
					}
				}
				for _, a := range el.Attr {
					switch a.Name.Local {
					case "id":
						anchors[f.Name+"#"+a.Value] = true
						if el.Name.Local == "aside" {
							if dest := back[f.Name+"#"+a.Value]; dest != "" {
								noteBack = epubRelative(f.Name, dest)
							}
						}
					case "href", "src":
						u, e := url.Parse(a.Value)
						if e != nil {
							return nil, e
						}
						if u.Scheme == "javascript" || u.Scheme == "data" || u.Scheme == "file" {
							return nil, fmt.Errorf("unsafe EPUB reference scheme %q", u.Scheme)
						}
						if u.IsAbs() || u.Host != "" {
							continue
						}
						dest := f.Name
						if u.Path != "" {
							dest = path.Join(path.Dir(f.Name), u.Path)
						}
						if u.Fragment != "" {
							dest += "#" + u.Fragment
						}
						refs = append(refs, dest)
					}
				}
				if path.Base(f.Name) == "cover.xhtml" && el.Name.Local == "svg" {
					end := int(dec.InputOffset())
					edited.Write(data[last : end-1])
					edited.WriteString(" role=\"img\" aria-labelledby=\"folio-cover-description\"><title id=\"folio-cover-description\">")
					if e = xml.EscapeText(&edited, []byte(alt)); e != nil {
						return nil, e
					}
					edited.WriteString("</title>")
					last = end
				}
				if path.Base(f.Name) == "cover.xhtml" && el.Name.Local == "img" {
					var esc bytes.Buffer
					if e = xml.EscapeText(&esc, []byte(alt)); e != nil {
						return nil, e
					}
					end := int(dec.InputOffset())
					tag := data[start:end]
					tag = epubAlt.ReplaceAll(tag, nil)
					pos := bytes.IndexByte(tag, ' ')
					if pos < 0 {
						return nil, fmt.Errorf("invalid EPUB cover image")
					}
					edited.Write(data[last:start])
					edited.Write(tag[:pos])
					edited.WriteString(" alt=\"")
					edited.Write(esc.Bytes())
					edited.WriteByte('"')
					edited.Write(tag[pos:])
					last = end
				}
			}
			if last > 0 {
				edited.Write(data[last:])
				data = edited.Bytes()
			}
		}
		header := zip.FileHeader{Name: f.Name, Method: f.Method}
		member, err := writer.CreateHeader(&header)
		if err != nil {
			return nil, err
		}
		if _, err = member.Write(data); err != nil {
			return nil, err
		}
	}
	if !members["META-INF/container.xml"] {
		return nil, fmt.Errorf("missing EPUB container")
	}
	for _, target := range refs {
		if !members[target] && !anchors[target] {
			return nil, fmt.Errorf("unresolved EPUB link %s", target)
		}
	}
	if err = writer.Close(); err != nil {
		return nil, err
	}
	if !coverFound {
		return nil, fmt.Errorf("configured EPUB cover missing from publication")
	}
	if !logoFound {
		return nil, fmt.Errorf("configured publisher logo missing from publication")
	}
	return dst.Bytes(), nil
}

// Add navigation that Pandoc's EPUB writer omits, using its emitted IDs and paths.
func epubNavigation(r *zip.Reader, byID, targets map[string]string) (map[string]string, map[string]string, error) {
	back := map[string]string{}
	landmarks := map[string]string{}
	for _, f := range r.File {
		if path.Ext(f.Name) != ".xhtml" {
			continue
		}
		if f.UncompressedSize64 > office.DataLimit {
			return nil, nil, fmt.Errorf("oversized EPUB reading document")
		}
		member, err := f.Open()
		if err != nil {
			return nil, nil, err
		}
		d := xml.NewDecoder(io.LimitReader(member, office.DataLimit))
		for {
			tok, e := d.Token()
			if e == io.EOF {
				break
			}
			if e != nil {
				member.Close()
				return nil, nil, e
			}
			el, ok := tok.(xml.StartElement)
			if !ok {
				continue
			}
			var id, href, kind string
			for _, a := range el.Attr {
				switch a.Name.Local {
				case "id":
					id = a.Value
				case "href":
					href = a.Value
				case "type":
					kind = a.Value
				}
			}
			if credit, ok := byID[id]; ok {
				if credit == "" {
					member.Close()
					return nil, nil, fmt.Errorf("duplicate EPUB attribution destination %s", id)
				}
				targets[f.Name+"#"+id] = credit
				byID[id] = ""
			}
			if kind == "noteref" && id != "" {
				base, frag, ok := strings.Cut(href, "#")
				if ok {
					dest := f.Name
					if base != "" {
						dest = path.Join(path.Dir(f.Name), base)
					}
					back[dest+"#"+frag] = f.Name + "#" + id
				}
			}
			switch id {
			case "cover":
				landmarks["cover"] = f.Name
			case "folio-title":
				landmarks["titlepage"] = f.Name + "#" + id
			case "folio-contents":
				landmarks["toc"] = f.Name + "#" + id
			}
			if (strings.HasPrefix(id, "folio-heading-") || id == "folio-body") && landmarks["bodymatter"] == "" {
				landmarks["bodymatter"] = f.Name + "#" + id
			}
		}
		member.Close()
	}
	return back, landmarks, nil
}

func epubRelative(from, to string) string {
	member, frag, has := strings.Cut(to, "#")
	rel, _ := filepath.Rel(path.Dir(from), member)
	if has {
		if from == member {
			return "#" + frag
		}
		return filepath.ToSlash(rel) + "#" + frag
	}
	return filepath.ToSlash(rel)
}

// Resolve the declared rootfile, unique publication identifier and reading order.
// A malformed writer result must never replace a previously published book.
func verifyEPUBIdentity(r *zip.Reader, wantID string) error {
	decode := func(name string, dest any) error {
		f, err := r.Open(name)
		if err != nil {
			return fmt.Errorf("EPUB member %s: %w", name, err)
		}
		defer f.Close()
		return xml.NewDecoder(io.LimitReader(f, office.DataLimit)).Decode(dest)
	}
	var container struct {
		Roots []struct {
			Path string `xml:"full-path,attr"`
		} `xml:"rootfiles>rootfile"`
	}
	if err := decode("META-INF/container.xml", &container); err != nil {
		return err
	}
	if len(container.Roots) != 1 {
		return fmt.Errorf("EPUB must identify one package rootfile")
	}
	var op struct {
		Version string `xml:"version,attr"`
		Unique  string `xml:"unique-identifier,attr"`
		IDs     []struct {
			ID    string `xml:"id,attr"`
			Value string `xml:",chardata"`
		} `xml:"metadata>identifier"`
		Title    string `xml:"metadata>title"`
		Language string `xml:"metadata>language"`
		Items    []struct {
			ID         string `xml:"id,attr"`
			Properties string `xml:"properties,attr"`
			Media      string `xml:"media-type,attr"`
		} `xml:"manifest>item"`
		Spine []struct {
			ID string `xml:"idref,attr"`
		} `xml:"spine>itemref"`
	}
	if err := decode(container.Roots[0].Path, &op); err != nil {
		return err
	}
	matched := false
	for _, id := range op.IDs {
		if id.ID == op.Unique && id.Value == wantID {
			matched = true
		}
	}
	if !strings.HasPrefix(op.Version, "3.") || !matched || op.Title == "" || op.Language == "" {
		return fmt.Errorf("EPUB package metadata does not identify the publication")
	}
	ids := map[string]bool{}
	nav, ncx := false, false
	for _, item := range op.Items {
		if item.ID == "" || ids[item.ID] {
			return fmt.Errorf("invalid EPUB manifest identifier")
		}
		ids[item.ID] = true
		for _, property := range strings.Fields(item.Properties) {
			if property == "nav" {
				nav = true
			}
		}
		if item.Media == "application/x-dtbncx+xml" {
			ncx = true
		}
	}
	if !nav || !ncx || len(op.Spine) == 0 {
		return fmt.Errorf("EPUB requires navigation, NCX and a reading order")
	}
	for _, ref := range op.Spine {
		if !ids[ref.ID] {
			return fmt.Errorf("unresolved EPUB spine entry %s", ref.ID)
		}
	}
	return nil
}

// The all-excluded navigation still points to the real opening heading.
// Replace only its menu label, preserving body content, spine and landmarks.
func neutralContentsLabel(data []byte, ncx bool) ([]byte, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	inContents := false
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return nil, fmt.Errorf("missing EPUB start-of-text navigation entry")
		}
		if err != nil {
			return nil, err
		}
		el, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		if el.Name.Local == "navMap" && ncx {
			inContents = true
		}
		if el.Name.Local == "nav" && !ncx {
			inContents = false
			for _, a := range el.Attr {
				if a.Name.Local == "type" && a.Value == "toc" {
					inContents = true
				}
			}
		}
		if !inContents || !(ncx && el.Name.Local == "text" || !ncx && el.Name.Local == "a") {
			continue
		}
		start := decoder.InputOffset()
		// Preserve both enclosing tags, even if the original label contains spans.
		depth := 1
		for depth > 0 {
			end := decoder.InputOffset()
			child, err := decoder.Token()
			if err != nil {
				return nil, err
			}
			switch child.(type) {
			case xml.StartElement:
				depth++
			case xml.EndElement:
				depth--
			}
			if depth == 0 {
				var out bytes.Buffer
				out.Write(data[:start])
				out.WriteString("Start of text")
				out.Write(data[end:])
				return out.Bytes(), nil
			}
		}
	}
}
