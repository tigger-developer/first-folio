// ABOUTME: Checks variable font discovery separately from editable-office policy.
package office

import (
	"bytes"
	"github.com/tigger-developer/first-folio/internal/config"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestVariableSourceRejectedByStaticReader(t *testing.T) {
	raw := make([]byte, 28)
	copy(raw, []byte{0, 1, 0, 0, 0, 1})
	copy(raw[12:], "fvar")
	if _, err := readOfficeFontInfo(bytes.NewReader(raw), int64(len(raw))); err == nil {
		t.Fatal("accepted variable office font")
	}
	if _, err := readDisplayFontInfo(bytes.NewReader(raw), int64(len(raw)), true); err == nil {
		t.Fatal("accepted malformed variable metadata")
	}
}

func TestEPUBInstantiatesExactVariableWeight(t *testing.T) {
	tool, err := exec.LookPath("fonttools")
	if err != nil {
		t.Skip("requires fonttools for creating and instantiating the variable test face")
	}
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command(tool, args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	base, err := filepath.Abs("../../fonts/iosevka-publish/IosevkaPublish-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}
	run("subset", base, "--text=AB", "--name-IDs=*", "--output-file=base.ttf")
	design := `<designspace format="4.1"><axes><axis tag="wght" name="Weight" minimum="400" maximum="700" default="400"/></axes><sources><source filename="base.ttf" name="regular"><location><dimension name="Weight" xvalue="400"/></location></source><source filename="base.ttf" name="bold"><location><dimension name="Weight" xvalue="700"/></location></source></sources></designspace>`
	if err = os.WriteFile(filepath.Join(dir, "fixture.designspace"), []byte(design), 0600); err != nil {
		t.Fatal(err)
	}
	fontDir := t.TempDir()
	run("varLib", "fixture.designspace", "-o", filepath.Join(fontDir, "variable.ttf"))
	style := Style{Font: config.Font{Family: "Iosevka Publish", Weight: "500"}}
	faces, warnings := resolveFonts([]string{style.Font.Family}, []string{fontDir}, map[string]Style{"title": style, "author": style}, dir)
	if len(warnings) > 0 {
		t.Fatal(warnings)
	}
	count := 0
	for _, f := range faces {
		if f.InstanceWeight() != 500 {
			continue
		}
		count++
		actual, e := readDisplayFontInfo(bytes.NewReader(f.Raw), int64(len(f.Raw)), true)
		if e != nil || actual.variable || actual.weight != 500 || !actual.editable() || actual.family != style.Font.Family {
			t.Fatalf("incorrect embedded instance: %v", e)
		}
	}
	if count != 1 {
		t.Fatalf("embedded %d exact-weight faces; want one shared static instance", count)
	}
}
