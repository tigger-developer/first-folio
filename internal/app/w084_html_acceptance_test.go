//go:build folio_acceptance

// ABOUTME: Exercises W084 through a newly built CLI outside the checkout.
// ABOUTME: Verifies equivalent output, exclusions, style hooks and atomic failures.
package app

import (
	"bytes"
	"encoding/xml"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAT084PublicCLIProducesEquivalentHTML(t *testing.T) {
	root, binary := w084BuildCLI(t)
	_ = root
	dir := t.TempDir()
	source := filepath.Join(dir, "worked.org")
	w084Write(t, source, "#+TITLE: Last Light\n#+AUTHOR: Taḋg\n* ACT ONE\n** Scene One\n**** AOIFE (quietly)\nFirst line.\nSecond line.[fn:n]\n\n[fn:n] Public note.\n")
	target := filepath.Join(dir, "worked.html")
	fileCmd := exec.Command(binary, "convert", source, target)
	fileCmd.Env = w084Env(dir)
	if raw, err := fileCmd.CombinedOutput(); err != nil {
		t.Fatalf("file conversion: %v\n%s", err, raw)
	}
	fileBytes, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	stdoutCmd := exec.Command(binary, "convert", source, "--to", "html")
	stdoutCmd.Env = w084Env(dir)
	var stdout, stderr bytes.Buffer
	stdoutCmd.Stdout, stdoutCmd.Stderr = &stdout, &stderr
	if err = stdoutCmd.Run(); err != nil {
		t.Fatalf("stdout conversion: %v; stderr=%s", err, stderr.String())
	}
	stdoutBytes := stdout.Bytes()
	if stderr.Len() != 0 {
		t.Fatalf("successful stdout conversion emitted diagnostics: %q", stderr.String())
	}
	if !bytes.Equal(fileBytes, stdoutBytes) {
		t.Fatalf("file and stdout differ\nfile=%s\nstdout=%s", fileBytes, stdoutBytes)
	}
	w084ValidateXML(t, fileBytes)
	for _, token := range []string{"folio-script", "Taḋg", "First line.<br", "folio-note-1", "folio-ref-1-1"} {
		if !bytes.Contains(fileBytes, []byte(token)) {
			t.Errorf("missing %q", token)
		}
	}
}

func TestAT084CanonicalExamplesAndStyles(t *testing.T) {
	root, binary := w084BuildCLI(t)
	dir := t.TempDir()
	for _, tc := range []struct{ source, style string }{{"examples/play-example.org", "british"}, {"examples/play-example.org", "us"}, {"examples/cold-open.org", "screenplay"}} {
		target := filepath.Join(dir, strings.ReplaceAll(tc.style+"-"+filepath.Base(tc.source), ".org", ".html"))
		cmd := exec.Command(binary, "convert", filepath.Join(root, tc.source), target, "--style", tc.style)
		cmd.Env = w084Env(dir)
		if raw, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", tc.style, err, raw)
		}
		raw, err := os.ReadFile(target)
		if err != nil {
			t.Fatal(err)
		}
		w084ValidateXML(t, raw)
		if !bytes.Contains(raw, []byte(`data-style="`+tc.style+`"`)) {
			t.Errorf("%s style absent", tc.style)
		}
		if !bytes.Contains(raw, []byte("folio-speech")) {
			t.Errorf("%s speech absent", tc.style)
		}
	}

	source := filepath.Join(dir, "switches.org")
	w084Write(t, source, "* CHARACTERS\n| ALICE | Witness |\n* INTRO-TOKEN\nIntro paragraph.\n* ACT ONE\n** Scene One\nScene intro.\n*** DIRECTION-TOKEN\n**** ALICE\nDIALOGUE-TOKEN[fn:n]\n*** TRANSITION-TOKEN :transition:\n\n[fn:n] NOTE-TOKEN\n")
	for _, tc := range []struct{ key, hidden string }{{"stage-directions", "DIRECTION-TOKEN"}, {"frontmatter", "INTRO-TOKEN"}, {"footnotes", "NOTE-TOKEN"}, {"character-table", "Witness"}, {"transitions", "TRANSITION-TOKEN"}} {
		configDir := filepath.Join(dir, tc.key)
		if err := os.Mkdir(configDir, 0o700); err != nil {
			t.Fatal(err)
		}
		input := filepath.Join(configDir, "switches.org")
		raw, err := os.ReadFile(source)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(input, raw, 0o600); err != nil {
			t.Fatal(err)
		}
		w084Write(t, filepath.Join(configDir, "script.yaml"), "render:\n  "+tc.key+": false\n")
		target := filepath.Join(configDir, "switches.html")
		cmd := exec.Command(binary, "convert", input, target)
		cmd.Env = w084Env(configDir)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("switch %s: %v\n%s", tc.key, err, output)
		}
		output, err := os.ReadFile(target)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(output, []byte(tc.hidden)) {
			t.Errorf("switch %s retained %q", tc.key, tc.hidden)
		}
		if !bytes.Contains(output, []byte("DIALOGUE-TOKEN")) {
			t.Errorf("switch %s removed unrelated dialogue", tc.key)
		}
	}
}

func TestAT084CombinedSourceExposesOnlyPublishableContent(t *testing.T) {
	root, binary := w084BuildCLI(t)
	dir := t.TempDir()
	source := filepath.Join(dir, "combined.org")
	w084Write(t, source, "* PRIVATE :noexport:\nNOEXPORT-TOKEN\n* LETTER :letter:\nLETTER-TOKEN\n* ACT ONE\n** Scene\n**** ALICE\nPUBLIC-TOKEN[fn:r] after.\n\n[fn:r] [Editor] wrote: REVIEW-TOKEN\n")
	target := filepath.Join(dir, "combined.html")
	cmd := exec.Command(binary, "convert", source, target)
	cmd.Env = w084Env(dir)
	if raw, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("convert: %v\n%s", err, raw)
	}
	raw, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	for _, hidden := range [][]byte{[]byte("NOEXPORT-TOKEN"), []byte("LETTER-TOKEN"), []byte("REVIEW-TOKEN")} {
		if bytes.Contains(raw, hidden) {
			t.Errorf("hidden token leaked: %s", hidden)
		}
	}
	if !bytes.Contains(raw, []byte("PUBLIC-TOKEN")) || !bytes.Contains(raw, []byte("after.")) {
		t.Fatal("public continuation missing")
	}
	aboutTarget := filepath.Join(dir, "about-time.html")
	cmd = exec.Command(binary, "convert", filepath.Join(root, "examples/about-time.org"), aboutTarget)
	cmd.Env = w084Env(dir)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("about-time conversion: %v\n%s", err, output)
	}
	about, err := os.ReadFile(aboutTarget)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(about, []byte("script you'll regret")) || bytes.Contains(about, []byte("I know you don't normally")) {
		t.Fatal("about-time letter subtree leaked")
	}
	if !bytes.Contains(about, []byte("A missing boy returns")) {
		t.Fatal("about-time public content after letter subtree missing")
	}
}

func TestAT084HTMLFailurePreservesExistingTarget(t *testing.T) {
	_, binary := w084BuildCLI(t)
	dir := t.TempDir()
	source := filepath.Join(dir, "bad.org")
	w084Write(t, source, "* ACT ONE\n** Scene\n**** ALICE\nMissing [fn:absent].\n")
	target := filepath.Join(dir, "existing.html")
	sentinel := []byte("existing-target-sentinel")
	w084Write(t, target, string(sentinel))
	cmd := exec.Command(binary, "convert", source, target)
	cmd.Env = w084Env(dir)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err == nil {
		t.Fatal("unresolved note unexpectedly succeeded")
	}
	if stdout.Len() != 0 || !strings.Contains(stderr.String(), "absent") {
		t.Fatalf("stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, sentinel) {
		t.Fatal("existing target changed")
	}

	blocked := filepath.Join(dir, "blocked.html")
	if err := os.Mkdir(blocked, 0o700); err != nil {
		t.Fatal(err)
	}
	w084Write(t, filepath.Join(blocked, "sentinel"), "keep")
	good := filepath.Join(dir, "good.org")
	w084Write(t, good, "* ACT ONE\n** Scene\n**** ALICE\nPublic.\n")
	cmd = exec.Command(binary, "convert", good, blocked)
	cmd.Env = w084Env(dir)
	stdout.Reset()
	stderr.Reset()
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err == nil {
		t.Fatal("publication over directory unexpectedly succeeded")
	}
	if stdout.Len() != 0 || stderr.Len() == 0 {
		t.Fatalf("publication failure streams stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
	if raw, err := os.ReadFile(filepath.Join(blocked, "sentinel")); err != nil || string(raw) != "keep" {
		t.Fatalf("publication failure damaged target: %q %v", raw, err)
	}
}

func w084BuildCLI(t *testing.T) (string, string) {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Clean(filepath.Join(dir, "..", ".."))
	binary := filepath.Join(t.TempDir(), "folio")
	cmd := exec.Command("go", "build", "-o", binary, "./cmd/folio")
	cmd.Dir = root
	if raw, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, raw)
	}
	return root, binary
}

func w084Env(dir string) []string {
	home := filepath.Join(dir, "home")
	_ = os.MkdirAll(home, 0o700)
	return append(os.Environ(), "HOME="+home)
}

func w084Write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func w084ValidateXML(t *testing.T, fragment []byte) {
	t.Helper()
	decoder := xml.NewDecoder(io.MultiReader(strings.NewReader("<root>"), bytes.NewReader(fragment), strings.NewReader("</root>")))
	for {
		_, err := decoder.Token()
		if err == io.EOF {
			return
		}
		if err != nil {
			t.Fatalf("invalid fragment: %v\n%s", err, fragment)
		}
	}
}
