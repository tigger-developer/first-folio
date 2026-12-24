// ABOUTME: Checks inherited signature typography and strict line overrides.
// ABOUTME: Guards against applying a relative size twice or changing the parent.
package manuscript

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRT097SignatureOverrides(t *testing.T) {
	dir := t.TempDir()
	load := func(extra string) (Config, error) {
		writeFile(t, filepath.Join(dir, "script.yaml"), "folio:\n  manuscript:\n    signature:\n      font: {family: Example, size: 0.8em}\n      "+extra+"\n")
		return LoadConfig(dir, Options{})
	}
	cfg, err := load("tagline: {font: {style: italic}}")
	if err != nil {
		t.Fatal(err)
	}
	s := cfg.Folio.Manuscript.Signature
	if s.Name != nil || s.Tagline == nil || s.Tagline.Font.Size != "1em" || s.Tagline.Font.Family != "Example" || s.Font.Size != "0.8em" || s.Font.Style == "italic" {
		t.Fatalf("inheritance: %+v", s)
	}
	for _, bad := range []string{"name: true", "name: {size: 3pt}", "name: {font: {size: invalid}}", "name: {font: {bogus: true}}"} {
		if _, err := load(bad); err == nil || !strings.Contains(err.Error(), "signature.name") {
			t.Errorf("%s: %v", bad, err)
		}
	}
}

func TestRT097SignatureIndent(t *testing.T) {
	for _, tc := range []struct {
		align       string
		left, right float64
		css         string
	}{
		{"right", 0, 20, "margin: 1.5em 2em 0em 0em"},
		{"left", 20, 0, "margin: 1.5em 0em 0em 2em"},
		{"center", 20, 20, "margin: 1.5em 2em 0em 2em"},
	} {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "script.yaml"), "folio:\n  manuscript:\n    signature:\n      align: "+tc.align+"\n      indent: 2em\n      font: {size: 10pt}\n")
		cfg, err := LoadConfig(dir, Options{})
		if err != nil {
			t.Fatal(err)
		}
		plan, err := officeLayout(cfg)
		if err != nil {
			t.Fatal(err)
		}
		s := plan.Styles["FolioSignature"]
		if s.Left != tc.left || s.Right != tc.right || s.First != 0 {
			t.Errorf("%s offsets %v %v %v", tc.align, s.Left, s.Right, s.First)
		}
		css, err := signatureCSS(cfg.Folio.Manuscript)
		if err != nil || !strings.Contains(css, tc.css) {
			t.Errorf("%s CSS %s %v", tc.align, css, err)
		}
	}
}
