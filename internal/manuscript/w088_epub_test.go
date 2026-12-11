// ABOUTME: Exercises manuscript EPUB publication through the real CLI and inspects the package.
// ABOUTME: Covers reader navigation, publication identity, asset isolation and failure atomicity.
package manuscript

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

func epubConvert(t *testing.T, bin, dir string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command(bin, append([]string{"manuscript"}, args...)...)
	cmd.Env = append(os.Environ(), "HOME="+filepath.Join(dir, "isolated-home"))
	cmd.Dir = t.TempDir()
	b, err := cmd.CombinedOutput()
	return string(b), err
}

func epubBook(t *testing.T, ext, dir string) []string {
	t.Helper()
	src := filepath.Join(dir, "first."+ext)
	next := filepath.Join(dir, "second."+ext)
	a := "---\ntitle: Orchard\nauthor: Nóra\nlanguage: en-IE\nidentifier: urn:example:orchard\nwordcount: 521 words\n---\n# First\n## Arrival\n“_This italic markup_,” she said. snake_case stays. An *apple*.[^fruit]\n\n[^fruit]: First note paragraph.\n\n    Second note paragraph.\n\n## Hidden <!-- noexport -->\nPrivateProbe\n"
	b := "# Second\n## Arrival\nColophonProbe.\n"
	if ext == "org" {
		a = "#+TITLE: Orchard\n#+AUTHOR: Nóra\n#+LANGUAGE: en-IE\n#+IDENTIFIER: urn:example:orchard\n#+WORDCOUNT: 521 words\n* First\n** Arrival\nAn /apple/.[fn:fruit]\n\n[fn:fruit] First note paragraph.\n\nSecond note paragraph.\n\n** Hidden :noexport:\nPrivateProbe\n"
		b = "* Second\n** Arrival\nColophonProbe.\n"
	}
	writeFile(t, src, a)
	writeFile(t, next, b)
	return []string{src, next}
}

type epubOPF struct {
	Version  string `xml:"version,attr"`
	ID       string `xml:"metadata>identifier"`
	Language string `xml:"metadata>language"`
	Title    string `xml:"metadata>title"`
	Creator  string `xml:"metadata>creator"`
	Items    []struct {
		ID    string `xml:"id,attr"`
		Href  string `xml:"href,attr"`
		Props string `xml:"properties,attr"`
		Media string `xml:"media-type,attr"`
	} `xml:"manifest>item"`
	Spine []struct {
		Ref string `xml:"idref,attr"`
	} `xml:"spine>itemref"`
}

func inspectEpub(t *testing.T, out string) (epubOPF, string, string, string) {
	t.Helper()
	files := logoMembers(t, out)
	var container struct {
		Roots []struct {
			Path string `xml:"full-path,attr"`
		} `xml:"rootfiles>rootfile"`
	}
	if err := xml.Unmarshal(files["META-INF/container.xml"], &container); err != nil || len(container.Roots) != 1 {
		t.Fatalf("container: %v %+v", err, container)
	}
	opath := container.Roots[0].Path
	var op epubOPF
	if err := xml.Unmarshal(files[opath], &op); err != nil {
		t.Fatal(err)
	}
	var nav, ncx string
	ids := map[string]string{}
	for _, item := range op.Items {
		n := path.Join(path.Dir(opath), item.Href)
		data, ok := files[n]
		if !ok {
			t.Fatalf("missing manifest member %s", n)
		}
		ids[item.ID] = string(data)
		if strings.Contains(item.Props, "nav") {
			nav = string(data)
		}
		if item.Media == "application/x-dtbncx+xml" {
			ncx = string(data)
		}
	}
	var body strings.Builder
	for _, ref := range op.Spine {
		v, ok := ids[ref.Ref]
		if !ok {
			t.Fatalf("unresolved spine item %s", ref.Ref)
		}
		body.WriteString(v)
	}
	return op, body.String(), nav, ncx
}

func TestRT088ManuscriptSemantics(t *testing.T) {
	bin := buildFontCLI(t)
	for _, ext := range []string{"md", "org"} {
		t.Run(ext, func(t *testing.T) {
			dir := t.TempDir()
			inputs := epubBook(t, ext, dir)
			out := filepath.Join(dir, "book.epub")
			msg, err := epubConvert(t, bin, dir, append(inputs, out)...)
			if err != nil {
				t.Fatal(err, msg)
			}
			op, body, nav, ncx := inspectEpub(t, out)
			if ext == "md" && (!strings.Contains(body, "<em>This italic markup</em>") || !strings.Contains(body, "snake_case")) {
				t.Fatal("Markdown dialogue emphasis or literal underscore lost in published XHTML")
			}
			if !strings.HasPrefix(op.Version, "3") || op.ID != "urn:example:orchard" || op.Language != "en-IE" || op.Title != "Orchard" || op.Creator != "Nóra" {
				t.Errorf("publication metadata: %+v", op)
			}
			for _, part := range []string{"First note paragraph.", "Second note paragraph.", "ColophonProbe", "521 words", "<em>apple</em>"} {
				if !strings.Contains(body, part) {
					t.Errorf("missing %q", part)
				}
			}
			if strings.Contains(body, "PrivateProbe") {
				t.Error("private section exported")
			}
			for _, menu := range []string{nav, ncx} {
				if strings.Count(strings.ToLower(menu), "arrival") < 2 || !strings.Contains(strings.ToLower(menu), "first") || !strings.Contains(strings.ToLower(menu), "second") {
					t.Error("missing hierarchical chapter labels")
				}
			}
		})
	}
}

func TestEPUBArtworkPathsAndNestedConfig(t *testing.T) {
	bin := buildFontCLI(t)
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "book.md"), "---\ntitle: Test\n---\n## Chapter\nDialogue.\n")
	writeFile(t, filepath.Join(dir, "art.png"), string(logoFixture(t, "png")))
	cfg := filepath.Join(dir, "script.yaml")
	run := func() string {
		t.Helper()
		cmd := exec.Command(bin, "manuscript", "$HOME/book.md", "${TMPDIR}/book.epub")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "HOME="+dir, "TMPDIR="+dir)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		return string(out)
	}
	writeFile(t, cfg, "folio:\n  cover-image:\n    path: ~/art.png\n  publisher-logo:\n    enabled: true\n    path: $TMPDIR/art.png\n")
	run()
	_, body, _, _ := inspectEpub(t, filepath.Join(dir, "book.epub"))
	if !strings.Contains(body, "Publisher logo") || !strings.Contains(body, "Cover of Test") {
		t.Fatal("missing cover or publisher logo")
	}
	writeFile(t, cfg, "unrelated: value\nfolio:\n  folio:\n    cover-image:\n      path: missing.png\n")
	msg := run()
	if !strings.Contains(msg, "folio.folio") || strings.Contains(msg, "unrelated") {
		t.Fatal(msg)
	}
}

func TestRT088AssetsAndIdentity(t *testing.T) {
	bin := buildFontCLI(t)
	dir := t.TempDir()
	src := filepath.Join(dir, "book.md")
	out := filepath.Join(dir, "book.epub")
	writeFile(t, src, "---\ntitle: Orchard\nauthor: Nóra\nidentifier: urn:example:source\nfolio:\n  cover-image:\n    path: art.png\n---\n## Arrival\nFruit.\n")
	raw := logoFixture(t, "png")
	writeFile(t, filepath.Join(dir, "art.png"), string(raw))
	cfg := filepath.Join(dir, "script.yaml")
	writeFile(t, cfg, "folio:\n  cover-image:\n    path: missing.jpg\n    alt: Red orchard\n")
	for i := 0; i < 2; i++ {
		msg, err := epubConvert(t, bin, dir, src, out)
		if err != nil {
			t.Fatal(err, msg)
		}
		op, body, _, _ := inspectEpub(t, out)
		covers := 0
		for _, it := range op.Items {
			if strings.Contains(it.Props, "cover-image") {
				covers++
			}
		}
		if covers != 1 || op.ID != "urn:example:source" || op.Language != "en" || !strings.Contains(body, "Red orchard") {
			t.Error("wrong cover or identity")
		}
		found := false
		for _, v := range logoMembers(t, out) {
			found = found || bytes.Equal(v, raw)
		}
		if !found {
			t.Error("source cover bytes missing")
		}
	}
	writeFile(t, src, "---\ntitle: Orchard\n---\nBodyProbe.\n")
	for _, ext := range []string{"pdf", "docx", "odt"} {
		if msg, err := epubConvert(t, bin, dir, src, filepath.Join(dir, "print."+ext)); err != nil {
			t.Errorf("%s read EPUB cover: %v %s", ext, err, msg)
		}
	}
	writeFile(t, cfg, "")
	var firstID string
	for i := 0; i < 2; i++ {
		msg, err := epubConvert(t, bin, dir, src, out)
		if err != nil || !strings.Contains(msg, "Warning: no EPUB identifier or ebook ISBN") {
			t.Fatalf("missing identifier: %v %s", err, msg)
		}
		op, _, _, _ := inspectEpub(t, out)
		if !strings.HasPrefix(op.ID, "urn:uuid:") || (i > 0 && op.ID != firstID) {
			t.Fatalf("unstable generated identifier %q", op.ID)
		}
		firstID = op.ID
	}
	for _, tc := range []struct{ yaml, key string }{{"identifier: stable\nlanguage: en_$$", "language"}, {"identifier: stable\nfolio:\n  cover-image:\n    path: missing.jpg", "cover-image"}} {
		writeFile(t, cfg, tc.yaml)
		writeFile(t, out, "sentinel")
		msg, err := epubConvert(t, bin, dir, src, out)
		b, _ := os.ReadFile(out)
		if err == nil || !strings.Contains(msg, tc.key) || string(b) != "sentinel" {
			t.Errorf("failure for %s: %v %s", tc.key, err, msg)
		}
	}
	writeFile(t, cfg, "identifier: fallback\nfolio:\n  cover-image:\n    enabled: false\n    path: missing.jpg\n  manuscript:\n    copyright:\n      isbn: 9780306406157\n")
	if msg, err := epubConvert(t, bin, dir, src, out); err != nil {
		t.Fatal(err, msg)
	}
	op, _, _, _ := inspectEpub(t, out)
	if op.ID != "urn:isbn:9780306406157" {
		t.Error(fmt.Sprintf("ISBN identifier = %q", op.ID))
	}
}

func TestRT088IndependentCoverAndNavigation(t *testing.T) {
	bin := buildFontCLI(t)
	dir := t.TempDir()
	inputs := epubBook(t, "org", dir)
	out := filepath.Join(dir, "book.epub")
	writeFile(t, filepath.Join(dir, "cover.jpg"), string(logoFixture(t, "jpg")))
	writeFile(t, filepath.Join(dir, "script.yaml"), "folio:\n  cover-image:\n    path: cover.jpg\n  manuscript:\n    title-page:\n      enabled: false\n    toc:\n      enabled: false\n    chapter:\n      show-number: true\n      prefix: 'Scene '\n      separator: ': '\n      number-reset: never\n")
	msg, err := epubConvert(t, bin, dir, append(inputs, out)...)
	if err != nil {
		t.Fatal(err, msg)
	}
	_, body, nav, ncx := inspectEpub(t, out)
	for _, s := range []string{"Scene 1: Arrival", "Scene 2: Arrival"} {
		for _, part := range []string{body, nav, ncx} {
			if !strings.Contains(part, s) {
				t.Errorf("heading %s missing", s)
			}
		}
	}
	if strings.Contains(body, "521 words") || strings.Contains(body, "epub:type=\"toc\"") || !strings.Contains(body, "Cover of Orchard") {
		t.Error("wrong spine contents with title page and visible contents disabled")
	}
}

func TestRT088WriterFailure(t *testing.T) {
	bin := buildFontCLI(t)
	dir := t.TempDir()
	inputs := epubBook(t, "md", dir)
	out := filepath.Join(dir, "book.epub")
	writeFile(t, out, "sentinel")
	cmd := exec.Command(bin, append([]string{"manuscript"}, append(inputs, out)...)...)
	// The binary is absolute. An empty executable search directory exercises an unavailable writer.
	cmd.Env = append(os.Environ(), "PATH="+dir, "HOME="+dir)
	raw, err := cmd.CombinedOutput()
	got, _ := os.ReadFile(out)
	if err == nil || !strings.Contains(strings.ToLower(string(raw)), "pandoc") || string(got) != "sentinel" {
		t.Fatalf("writer failure: %v %s", err, raw)
	}
}
