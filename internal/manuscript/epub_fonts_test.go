// ABOUTME: Exercises display font embedding through the published EPUB package.
// ABOUTME: Checks font resources, role selectors and original creator metadata.
package manuscript

import (
	"github.com/tigger-developer/first-folio/internal/office"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestEPUBDisplayFonts(t *testing.T) {
	dir := t.TempDir()
	input, output := filepath.Join(dir, "book.md"), filepath.Join(dir, "book.epub")
	writeFile(t, input, `---
title: A Mixed Title
author: Taḋg Paul
subtitle: The Subtitle
date: "2026-12-13"
version: v1
contact-name: Contact Name
wordcount: 23711 words
folio:
  manuscript:
    heading:
      font: {family: Iosevka Publish, weight: regular}
    title-page:
      title: {font: {family: Iosevka Publish}}
      subtitle: {font: {family: Iosevka Publish}}
      date: {font: {family: Iosevka Publish}}
      version: {font: {family: Iosevka Publish}}
      contact: {font: {family: Iosevka Publish}}
      wordcount: {font: {family: Iosevka Publish}}
      author:
        font: {family: Iosevka Publish, weight: regular, case: upper}
---
# Part One

## First Chapter

Reader-selected body.
`)
	if msg, err := epubConvert(t, buildFontCLI(t), dir, input, output); err != nil {
		t.Fatalf("%v: %s", err, msg)
	}
	files := logoMembers(t, output)
	var css, opf, html string
	for name, data := range files {
		switch filepath.Ext(name) {
		case ".css":
			css += string(data)
		case ".opf":
			opf += string(data)
		case ".xhtml":
			html += string(data)
		}
	}
	for _, want := range []string{"@font-face", ".folio-part", ".folio-chapter", "#folio-title > h1", ".folio-author", ".folio-subtitle", ".folio-date", ".folio-version", ".folio-contact", ".folio-wordcount"} {
		if !strings.Contains(css, want) {
			t.Errorf("stylesheet lacks %s", want)
		}
	}
	if !strings.Contains(opf, "fonts/") || !strings.Contains(opf, "Taḋg Paul") || !strings.Contains(html, "folio-author") {
		t.Error("missing embedded font, creator or author role")
	}
	links := regexp.MustCompile(`url\('\.\./(fonts/[^']+)'\)`).FindAllStringSubmatch(css, -1)
	if len(links) == 0 {
		t.Fatal("no packaged face URLs")
	}
	seen := map[string]bool{}
	for _, link := range links {
		name := link[1]
		if seen[name] || len(files["EPUB/"+name]) < 12 || !strings.Contains(opf, name) {
			t.Fatalf("invalid or duplicate packaged font %s", name)
		}
		seen[name] = true
	}
	if !strings.Contains(html, `<h1 class="folio-part"`) || !strings.Contains(html, `<h2 class="folio-chapter"`) {
		t.Error("selectors do not target the published headings")
	}
	if strings.Contains(css, "body { font-family:") {
		t.Error("body family overridden")
	}
}

func TestEPUBUnavailableDisplayFace(t *testing.T) {
	var warnings strings.Builder
	css, args, err := epubDisplayFonts(t.TempDir(), map[string]office.Style{
		".folio-author": {Font: FontConfig{Family: "Missing First Folio Test Face", Weight: "regular", Style: "regular"}},
	}, &warnings)
	if err != nil || len(args) != 0 || css != "" || !strings.Contains(warnings.String(), ".folio-author") {
		t.Fatalf("css=%q args=%q warning=%q err=%v", css, args, warnings.String(), err)
	}
}
