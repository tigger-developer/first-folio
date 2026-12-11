// ABOUTME: Exercises manuscript publisher artwork through the real command.
// ABOUTME: Checks asset validation, physical geometry and source overrides.
package manuscript

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const logoSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 60"><rect width="100" height="50" fill="#db127a"/></svg>`

func logoFixture(t *testing.T, ext string) []byte {
	t.Helper()
	if ext == "svg" {
		return []byte(logoSVG)
	}
	img := image.NewNRGBA(image.Rect(0, 0, 120, 60))
	for y := 5; y < 55; y++ {
		for x := 5; x < 115; x++ {
			img.Set(x, y, color.NRGBA{219, 18, 122, 255})
		}
	}
	var b bytes.Buffer
	var err error
	if ext == "png" {
		err = png.Encode(&b, img)
	} else {
		err = jpeg.Encode(&b, img, nil)
	}
	if err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
func logoRun(t *testing.T, bin, dir, mode, input, output string) (string, error) {
	t.Helper()
	cmd := exec.Command(bin, mode, input, output)
	if mode == "letter" {
		cmd = exec.Command(bin, mode, input, "--format", "docx", "--dir", filepath.Dir(output))
	}
	cmd.Dir = t.TempDir()
	cmd.Env = append(os.Environ(), "HOME="+filepath.Join(dir, "empty-home"))
	b, e := cmd.CombinedOutput()
	return string(b), e
}
func logoSource(t *testing.T, dir, ext string) string {
	t.Helper()
	p := filepath.Join(dir, "book."+ext)
	s := "---\ntitle: LogoProbe\nauthor: AuthorProbe\nwordcount: CountProbe\n---\n\nBodyProbe.\n"
	if ext == "org" {
		s = "#+TITLE: LogoProbe\n#+AUTHOR: AuthorProbe\n#+WORDCOUNT: CountProbe\n* Chapter\nBodyProbe.\n"
	}
	writeFile(t, p, s)
	return p
}
func logoConfig(t *testing.T, dir, path, fields string) {
	t.Helper()
	if !strings.Contains(fields, "    enabled:") || strings.HasPrefix(fields, "  manuscript:") {
		fields = "    enabled: true\n" + fields
	}
	if !strings.Contains(fields, "bottom-offset:") {
		fields = "    bottom-offset: 20mm\n" + fields
	}
	writeFile(t, filepath.Join(dir, "script.yaml"), "folio:\n  publisher-logo:\n    path: "+path+"\n"+fields)
}
func logoMembers(t *testing.T, p string) map[string][]byte {
	t.Helper()
	z, e := zip.OpenReader(p)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	m := map[string][]byte{}
	for _, f := range z.File {
		r, e := f.Open()
		if e != nil {
			t.Fatal(e)
		}
		b, e := io.ReadAll(r)
		r.Close()
		if e != nil {
			t.Fatal(e)
		}
		m[f.Name] = b
	}
	return m
}
func TestRT087AssetValidation(t *testing.T) {
	bin := buildFontCLI(t)
	dir := t.TempDir()
	src := logoSource(t, dir, "md")
	t.Run("header dimensions", func(t *testing.T) {
		writeFile(t, filepath.Join(dir, "pretend.png"), "GIF89a")
		logoConfig(t, dir, "pretend.png", "")
		msg, err := logoRun(t, bin, dir, "manuscript", src, filepath.Join(dir, "pretend.docx"))
		if err == nil || !strings.Contains(msg, "folio.publisher-logo.path") {
			t.Errorf("GIF with PNG extension: %v %s", err, msg)
		}
		for _, size := range [][2]uint32{{32769, 1}, {12000, 10000}} {
			raw := logoFixture(t, "png")
			binary.BigEndian.PutUint32(raw[16:20], size[0])
			binary.BigEndian.PutUint32(raw[20:24], size[1])
			binary.BigEndian.PutUint32(raw[29:33], crc32.ChecksumIEEE(raw[12:29]))
			writeFile(t, filepath.Join(dir, "huge.png"), string(raw))
			logoConfig(t, dir, "huge.png", "")
			msg, err := logoRun(t, bin, dir, "manuscript", src, filepath.Join(dir, "huge.docx"))
			if err == nil || !strings.Contains(msg, "folio.publisher-logo.path") || !(strings.Contains(msg, "limit") || strings.Contains(msg, "exceed")) {
				t.Errorf("%v: %v %s", size, err, msg)
			}
		}
	})
	t.Run("svg token limit", func(t *testing.T) {
		raw := strings.Replace(logoSVG, "</svg>", strings.Repeat("<g/>", 50001)+"</svg>", 1)
		writeFile(t, filepath.Join(dir, "deep.svg"), raw)
		logoConfig(t, dir, "deep.svg", "")
		msg, err := logoRun(t, bin, dir, "manuscript", src, filepath.Join(dir, "deep.docx"))
		if err == nil || !strings.Contains(msg, "folio.publisher-logo.path") {
			t.Errorf("over token limit: %v %s", err, msg)
		}
	})
	t.Run("bounded inputs", func(t *testing.T) {
		for _, tc := range []struct {
			name, reason string
			limit        int64
		}{
			{"large.png", "size", 100 << 20}, {"large.svg", "size", 10 << 20},
		} {
			path := filepath.Join(dir, tc.name)
			writeFile(t, path, string(logoFixture(t, filepath.Ext(path)[1:])))
			if err := os.Truncate(path, tc.limit+1); err != nil {
				t.Fatal(err)
			}
			logoConfig(t, dir, tc.name, "")
			msg, err := logoRun(t, bin, dir, "manuscript", src, filepath.Join(dir, "oversize.docx"))
			if err == nil || !strings.Contains(msg, "folio.publisher-logo.path") {
				t.Errorf("%s above %d bytes: %v %s", tc.name, tc.limit, err, msg)
			}
		}
		logoConfig(t, dir, ".", "")
		msg, err := logoRun(t, bin, dir, "manuscript", src, filepath.Join(dir, "directory.docx"))
		if err == nil || !strings.Contains(msg, "folio.publisher-logo.path") {
			t.Errorf("directory accepted: %v %s", err, msg)
		}
	})
	t.Run("local fragment and intrinsic pixel size", func(t *testing.T) {
		raw := `<svg xmlns="http://www.w3.org/2000/svg" width="120px" height="60px"><defs><rect id="mark" width="100" height="50"/></defs><use href="#mark"/></svg>`
		writeFile(t, filepath.Join(dir, "local.svg"), raw)
		logoConfig(t, dir, "local.svg", "")
		out := filepath.Join(dir, "local.docx")
		if msg, err := logoRun(t, bin, dir, "manuscript", src, out); err != nil {
			t.Fatal(err, msg)
		}
		for _, part := range logoMembers(t, out) {
			if bytes.Equal(part, []byte(raw)) {
				return
			}
		}
		t.Error("self-contained vector missing from package")
	})
	for _, ext := range []string{"png", "jpg", "svg"} {
		t.Run(ext, func(t *testing.T) {
			raw := logoFixture(t, ext)
			name := "art." + ext
			writeFile(t, filepath.Join(dir, name), string(raw))
			logoConfig(t, dir, name, "")
			out := filepath.Join(dir, "book.docx")
			if b, e := logoRun(t, bin, dir, "manuscript", src, out); e != nil {
				t.Fatalf("%v %s", e, b)
			}
			n := 0
			for _, b := range logoMembers(t, out) {
				if bytes.Equal(b, raw) {
					n++
				}
			}
			if n != 1 {
				t.Errorf("original image parts = %d, want 1", n)
			}
		})
	}
	cases := map[string]string{"empty": "", "malformed": "<svg", "dimensionless": "<svg/>", "unsupported": "GIF89a", "script": "<script/>", "foreign": "<foreignObject/>", "handler": "<rect onclick='x'/>", "entity": "<!DOCTYPE svg><svg/>", "external": "<image href='https://example.invalid/a'/>", "data": "<image href='data:text/plain,x'/>"}
	for key, v := range cases {
		t.Run(key, func(t *testing.T) {
			if strings.HasPrefix(v, "<") && !strings.HasPrefix(v, "<svg") && !strings.HasPrefix(v, "<!") {
				v = strings.Replace(logoSVG, "</svg>", v+"</svg>", 1)
			}
			writeFile(t, filepath.Join(dir, "bad.svg"), v)
			logoConfig(t, dir, "bad.svg", "")
			b, e := logoRun(t, bin, dir, "manuscript", src, filepath.Join(dir, "bad.docx"))
			if e == nil || !strings.Contains(b, "folio.publisher-logo.path") {
				t.Errorf("invalid %s: %v %s", key, e, b)
			}
		})
	}
}
func TestRT087ModeAndVisibility(t *testing.T) {
	bin := buildFontCLI(t)
	dir := t.TempDir()
	src := logoSource(t, dir, "md")
	raw := logoFixture(t, "png")
	writeFile(t, filepath.Join(dir, "art.png"), string(raw))
	for _, logo := range []bool{false, true} {
		for _, count := range []bool{false, true} {
			logoConfig(t, dir, "art.png", fmt.Sprintf("    enabled: %t\n  manuscript:\n    title-page:\n      include-wordcount: %t\n", logo, count))
			out := filepath.Join(dir, "matrix.docx")
			if b, e := logoRun(t, bin, dir, "manuscript", src, out); e != nil {
				t.Fatal(b, e)
			}
			parts := logoMembers(t, out)
			seen := false
			for _, p := range parts {
				seen = seen || bytes.Equal(raw, p)
			}
			if seen != logo || bytes.Contains(parts["word/document.xml"], []byte("CountProbe")) != count {
				t.Errorf("logo=%t count=%t: wrong independent visibility", logo, count)
			}
		}
	}
	logoConfig(t, dir, "art.png", "")
	for _, m := range []string{"convert", "letter"} {
		out := filepath.Join(dir, m+".docx")
		src := filepath.Join(dir, m+".org")
		writeFile(t, src, "#+TITLE: Probe\n* ACT ONE\n** Scene One\n**** ALICE\nA line.\n")
		if m == "letter" {
			writeFile(t, src, "#+AUTHOR: Probe\n* Letters :letter:\n** Subject :subject:\nContent.\n*** Recipient :to:\n**** Theatre :org:\n")
			out = filepath.Join(t.TempDir(), "letter.docx")
		}
		b, e := logoRun(t, bin, dir, m, src, out)
		if e == nil || !strings.Contains(b, "folio.publisher-logo") {
			t.Errorf("%s: %v %s", m, e, b)
		}
		if _, e = os.Stat(out); !os.IsNotExist(e) {
			t.Errorf("%s published output", m)
		}
		if m == "letter" {
			entries, err := os.ReadDir(filepath.Dir(out))
			if err != nil || len(entries) != 0 {
				t.Errorf("letter output directory: %v %v", entries, err)
			}
		}
	}
}

func TestRT087Geometry(t *testing.T) {
	bin := buildFontCLI(t)
	dir := t.TempDir()
	src := logoSource(t, dir, "md")
	t.Run("fit and empty group", func(t *testing.T) {
		writeFile(t, filepath.Join(dir, "art.svg"), logoSVG)
		for _, fields := range []string{"      include-author: false\n", "      include-author: false\n      include-title: false\n      include-subtitle: false\n"} {
			logoConfig(t, dir, "art.svg", "  manuscript:\n    title-page:\n"+fields)
			out := filepath.Join(dir, "empty.docx")
			if msg, err := logoRun(t, bin, dir, "manuscript", src, out); err != nil {
				t.Fatal(err, msg)
			}
			body := logoMembers(t, out)["word/document.xml"]
			if !bytes.Contains(body, []byte(`cx="1080000"`)) || bytes.Contains(body, []byte("AuthorProbe")) {
				t.Error("expected default-sized image without author")
			}
		}
		logoConfig(t, dir, "art.svg", "    size: 600mm\n")
		for _, ext := range []string{"pdf", "docx", "odt"} {
			out := filepath.Join(dir, "overflow."+ext)
			writeFile(t, out, "prior")
			msg, err := logoRun(t, bin, dir, "manuscript", src, out)
			if err == nil || !strings.Contains(strings.ToLower(msg), "fit") {
				t.Errorf("%s overflow: %v %s", ext, err, msg)
			}
			if b, err := os.ReadFile(out); err != nil || string(b) != "prior" {
				t.Errorf("%s overflow replaced target", ext)
			}
		}
	})
	for _, c := range []struct {
		box  string
		w, h int
	}{{"120 60", 1080000, 540000}, {"60 120", 540000, 1080000}, {"60 60", 1080000, 1080000}} {
		writeFile(t, filepath.Join(dir, "art.svg"), strings.Replace(logoSVG, "120 60", c.box, 1))
		logoConfig(t, dir, "art.svg", "    size: 30mm\n    bottom-offset: 20mm\n")
		out := filepath.Join(dir, "book.docx")
		if b, e := logoRun(t, bin, dir, "manuscript", src, out); e != nil {
			t.Fatalf("%v %s", e, b)
		}
		doc := logoMembers(t, out)["word/document.xml"]
		d := xml.NewDecoder(bytes.NewReader(doc))
		found := 0
		for {
			tok, e := d.Token()
			if e == io.EOF {
				break
			}
			if e != nil {
				t.Fatal(e)
			}
			if el, ok := tok.(xml.StartElement); ok && el.Name.Local == "extent" {
				attrs := map[string]string{}
				for _, a := range el.Attr {
					attrs[a.Name.Local] = a.Value
				}
				if attrs["cx"] == fmt.Sprint(c.w) && attrs["cy"] == fmt.Sprint(c.h) {
					found++
				}
			}
		}
		if found != 1 {
			t.Errorf("extent %dx%d found %d times", c.w, c.h, found)
		}
	}
}
func TestRT087Cascade(t *testing.T) {
	bin := buildFontCLI(t)
	dir := t.TempDir()
	src := logoSource(t, dir, "md")
	raw := logoFixture(t, "png")
	global := filepath.Join(dir, "empty-home", ".config", "first-folio")
	if err := os.MkdirAll(global, 0700); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(global, "script.yaml"), "folio:\n  publisher-logo:\n    path: global-missing.png\n    size: 42mm\n")
	writeFile(t, filepath.Join(dir, "art.png"), string(raw))
	writeFile(t, src, "---\ntitle: SourceProbe\nfolio:\n  publisher-logo:\n    path: art.png\n---\nBody.\n")
	logoConfig(t, dir, "missing.png", "")
	out := filepath.Join(dir, "book.docx")
	if b, e := logoRun(t, bin, dir, "manuscript", src, out); e != nil {
		t.Fatalf("%v %s", e, b)
	}
	found := false
	for _, b := range logoMembers(t, out) {
		found = found || bytes.Equal(b, raw)
	}
	if !found {
		t.Error("winning source artwork absent")
	}
	if !bytes.Contains(logoMembers(t, out)["word/document.xml"], []byte(`cx="1512000"`)) {
		t.Error("42mm user size lost when local/source path merged")
	}
	src = logoSource(t, dir, "org")
	for _, c := range []string{"    enabled: false\n", "  manuscript:\n    title-page:\n      enabled: false\n"} {
		logoConfig(t, dir, "missing.png", c)
		if b, e := logoRun(t, bin, dir, "manuscript", src, out); e != nil {
			t.Errorf("disabled logo: %v %s", e, b)
		}
	}
}

func TestRT087WordCountCollision(t *testing.T) {
	bin := buildFontCLI(t)
	dir := t.TempDir()
	src := logoSource(t, dir, "md")
	writeFile(t, filepath.Join(dir, "art.svg"), logoSVG)
	for _, ext := range []string{"pdf", "docx", "odt"} {
		out := filepath.Join(dir, "book."+ext)
		writeFile(t, out, "prior")
		// Anchor the count to the bottom centre of the text area in each writer.
		logoConfig(t, dir, "art.svg", "    bottom-offset: 0mm\n  manuscript:\n    title-page:\n      wordcount:\n        align: bottom-center\n")
		msg, err := logoRun(t, bin, dir, "manuscript", src, out)
		prior, _ := os.ReadFile(out)
		if err == nil || !strings.Contains(strings.ToLower(msg), "overlap") || string(prior) != "prior" {
			t.Errorf("%s overlap: %v %s", ext, err, msg)
		}
		logoConfig(t, dir, "art.svg", "    bottom-offset: 0mm\n  manuscript:\n    title-page:\n      include-wordcount: false\n")
		if msg, err = logoRun(t, bin, dir, "manuscript", src, out); err != nil {
			t.Errorf("%s logo alone: %v %s", ext, err, msg)
		}
	}
}

func TestInkscapePublisherLogo(t *testing.T) {
	const root = `<svg xmlns="http://www.w3.org/2000/svg" xmlns:s="http://sodipodi.sourceforge.net/DTD/sodipodi-0.dtd" viewBox="0 0 120 60">`
	for _, tc := range []struct {
		view  string
		valid bool
	}{
		{`<s:namedview id="view"/><path d="M0 0h10"/>`, true},
		{`<s:namedview onload="bad"/>`, false},
		{`<s:namedview><script/></s:namedview>`, false},
		{`<s:other/>`, false},
	} {
		_, _, err := publisherSVG([]byte(root + tc.view + "</svg>"))
		if (err == nil) != tc.valid {
			t.Errorf("%s: %v", tc.view, err)
		}
	}
}

func TestRT087SVGStyles(t *testing.T) {
	for _, tc := range []struct {
		css   string
		valid bool
	}{
		{".mark { fill:rgb(200,20,20); stroke:#444 }", true},
		{".mark { fill:url(https://example.invalid/paint) }", false},
		{"@import 'paint.css';", false},
		{".mark { fill:expression(active) }", false},
	} {
		raw := strings.Replace(logoSVG, "</svg>", "<style>"+tc.css+"</style></svg>", 1)
		_, _, err := publisherSVG([]byte(raw))
		if (err == nil) != tc.valid {
			t.Errorf("%q, accepted=%t: %v", tc.css, err == nil, err)
		}
	}
}
