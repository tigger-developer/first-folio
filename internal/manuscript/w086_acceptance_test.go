//go:build folio_acceptance

// ABOUTME: Exercises W086 through a newly built CLI and real rendered outputs.
// ABOUTME: Verifies cross-format counts and atomic failure for invalid formats.
package manuscript

import (
	"archive/zip"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAT086RenderedFormatsShareAutomaticCount(t *testing.T) {
	root := w086ProjectRoot(t)
	binary := w086BuildCLI(t, root)
	for _, sourceCase := range []struct{ name, ext, body string }{
		{"markdown", ".md", "---\ntitle: Count Probe\nwordcount: auto\n---\n# Hidden Heading\n\nOne two three four.\n\n- hidden list sentinel\n"},
		{"org", ".org", "#+TITLE: Count Probe\n#+WORDCOUNT: auto\n* Hidden Heading\n\nOne two three four.\n\n- hidden list sentinel\n"},
	} {
		t.Run(sourceCase.name, func(t *testing.T) {
			dir := t.TempDir()
			input := filepath.Join(dir, "input"+sourceCase.ext)
			if err := os.WriteFile(input, []byte(sourceCase.body), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "script.yaml"), []byte("folio:\n  manuscript:\n    wordcount-format: \"105,001 words\"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			for _, ext := range []string{".pdf", ".docx", ".odt"} {
				output := filepath.Join(dir, "output"+ext)
				cmd := exec.Command(binary, "manuscript", input, output)
				cmd.Env = append(os.Environ(), "HOME="+filepath.Join(dir, "home"))
				if raw, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("%s render: %v\n%s", ext, err, raw)
				}
				text := w086RenderedText(t, output)
				if !strings.Contains(text, "4 words") {
					t.Fatalf("%s missing automatic count in %q", ext, text)
				}
				if strings.Contains(text, "hidden list sentinel words") {
					t.Fatalf("%s counted excluded list", ext)
				}
			}
		})
	}
}

func TestAT086InvalidFormatPreservesPublishedOutput(t *testing.T) {
	root := w086ProjectRoot(t)
	binary := w086BuildCLI(t, root)
	dir := t.TempDir()
	input := filepath.Join(dir, "input.md")
	if err := os.WriteFile(input, []byte("---\ntitle: Probe\nwordcount: auto\n---\nOne two three.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "script.yaml"), []byte("folio:\n  manuscript:\n    wordcount-format: words\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, ext := range []string{".pdf", ".docx", ".odt"} {
		output := filepath.Join(dir, "existing"+ext)
		sentinel := []byte("existing-target-sentinel")
		if err := os.WriteFile(output, sentinel, 0o600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(binary, "manuscript", input, output)
		cmd.Env = append(os.Environ(), "HOME="+filepath.Join(dir, "home"))
		raw, err := cmd.CombinedOutput()
		if err == nil {
			t.Fatalf("%s invalid format unexpectedly succeeded", ext)
		}
		if !bytes.Contains(raw, []byte("folio.manuscript.wordcount-format")) {
			t.Fatalf("%s diagnostic = %q", ext, raw)
		}
		got, readErr := os.ReadFile(output)
		if readErr != nil {
			t.Fatal(readErr)
		}
		if !bytes.Equal(got, sentinel) {
			t.Fatalf("%s replaced existing target", ext)
		}
	}
}

func w086ProjectRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Clean(filepath.Join(dir, "..", ".."))
}

func w086BuildCLI(t *testing.T, root string) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "folio")
	cmd := exec.Command("go", "build", "-o", binary, "./cmd/folio")
	cmd.Dir = root
	if raw, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("building folio: %v\n%s", err, raw)
	}
	return binary
}

func w086RenderedText(t *testing.T, path string) string {
	t.Helper()
	switch filepath.Ext(path) {
	case ".pdf":
		cmd := exec.Command("pdftotext", path, "-")
		raw, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("extracting PDF: %v\n%s", err, raw)
		}
		return string(raw)
	case ".docx", ".odt":
		reader, err := zip.OpenReader(path)
		if err != nil {
			t.Fatal(err)
		}
		defer reader.Close()
		var out strings.Builder
		for _, file := range reader.File {
			if file.Name != "word/document.xml" && file.Name != "content.xml" {
				continue
			}
			stream, err := file.Open()
			if err != nil {
				t.Fatal(err)
			}
			raw := new(bytes.Buffer)
			if _, err = raw.ReadFrom(stream); err != nil {
				stream.Close()
				t.Fatal(err)
			}
			stream.Close()
			out.Write(raw.Bytes())
		}
		return out.String()
	default:
		t.Fatalf("unsupported output %s", path)
		return ""
	}
}
