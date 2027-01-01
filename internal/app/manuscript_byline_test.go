// ABOUTME: Exercises manuscript byline order through the installed-shaped CLI.
// ABOUTME: Checks paged layout, editable credit styles and EPUB spine content.
package app

import (
	"fmt"
	"math"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const creditConfig = "folio:\n  manuscript:\n    toc: {enabled: false}\n    title-page:\n"
const creditKey = "      author-before-subtitle: "
const creditLong = " with a foreword on the history of the orchard and an afterword on the revival of traditional methods of cultivation EndProbe"

type titleCase struct {
	name, settings, omit string
	independent, long    bool
}

func (c titleCase) source(org bool) string {
	var b strings.Builder
	if !org {
		b.WriteString("---\n")
	}
	subtitle := "CreditProbe"
	if c.long {
		subtitle += creditLong
	}
	for _, field := range [][2]string{{"title", "TitleProbe"}, {"author", "WriterProbe"}, {"subtitle", subtitle}, {"attribution", "by"}, {"language", "en"}} {
		if slices.Contains(strings.Fields(c.omit), field[0]) || org && field[0] == "attribution" {
			continue
		}
		if org {
			fmt.Fprintf(&b, "#+%s: %s\n", strings.ToUpper(field[0]), field[1])
		} else {
			fmt.Fprintf(&b, "%s: %s\n", field[0], field[1])
		}
	}
	if org {
		b.WriteString("* Chapter\n")
	} else {
		b.WriteString("---\n## Chapter\n")
	}
	return b.String() + "\nBodyProbe.\n"
}

func (c titleCase) config(value string) string {
	s := creditConfig + "      author:\n        font: {family: XCharter, size: 12pt, case: upper}\n      subtitle:\n        font: {family: XCharter, size: 12pt, style: italic}\n"
	for _, line := range strings.Fields(c.settings) {
		key, val, _ := strings.Cut(line, "=")
		switch key {
		case "author", "subtitle":
			s = strings.Replace(s, key+":\n", key+":\n        align: "+val+"\n", 1)
		case "title":
			s += "      title: {align: " + val + "}\n"
		default:
			s += "      " + key + ": " + val + "\n"
		}
	}
	if value != "" {
		s += creditKey + value + "\n"
	}
	return s
}

func (c titleCase) want(authorFirst bool) []string {
	if strings.Contains(c.settings, "enabled=false") {
		return nil
	}
	keys := []string{"title", "subtitle", "author"}
	if authorFirst {
		keys[1], keys[2] = keys[2], keys[1]
	}
	var want []string
	for _, k := range keys {
		if !slices.Contains(strings.Fields(c.omit), k) && !strings.Contains(c.settings, "include-"+k+"=false") {
			want = append(want, map[string]string{"title": "TitleProbe", "author": "WriterProbe", "subtitle": "CreditProbe"}[k])
		}
	}
	return want
}

func TestRT106_1TitleOrder(t *testing.T) {
	bin := officeBuild(t)
	for _, style := range []string{"british", "us"} {
		for _, long := range []bool{false, true} {
			c := titleCase{name: fmt.Sprintf("%s-long-%t", style, long), long: long}
			t.Run(c.name, func(t *testing.T) { checkTitleCases(t, bin, c, style, []string{"", "false", "true"}) })
		}
	}
}

func TestRT106_2TitleBoundaries(t *testing.T) {
	bin := officeBuild(t)
	for _, c := range []titleCase{
		{name: "no-author", omit: "author"}, {name: "no-subtitle", omit: "subtitle"}, {name: "neither", omit: "author subtitle"},
		{name: "hide-author", settings: "include-author=false"}, {name: "hide-subtitle", settings: "include-subtitle=false"},
		{name: "hide-both", settings: "include-author=false include-subtitle=false"},
		{name: "anchor-author", settings: "author=top-left", independent: true},
		{name: "anchor-subtitle", settings: "subtitle=bottom-right", independent: true},
		{name: "anchor-both", settings: "author=top-left subtitle=bottom-right", independent: true},
		{name: "anchor-title", settings: "title=top-center"},
		{name: "hide-title", settings: "include-title=false"}, {name: "disabled", settings: "enabled=false"},
	} {
		t.Run(c.name, func(t *testing.T) { checkTitleCases(t, bin, c, "british", []string{"false", "true"}) })
	}
}

func checkTitleCases(t *testing.T, bin string, c titleCase, style string, values []string) {
	t.Helper()
	dir := t.TempDir()
	src := proseSource(t, dir, "book."+map[string]string{"british": "md", "us": "org"}[style], c.source(style == "us"))
	env := officeEnv(t, dir, nil)
	var officeFiles []string
	baselineXML := map[string][]*officeXML{}
	// Compare unchanged native layouts directly. A second LibreOffice export
	// of identical content and styles provides no further ordering evidence.
	changed := !c.independent && !slices.Equal(c.want(false), c.want(true))
	var identity string
	for _, v := range values {
		proseSource(t, dir, "script.yaml", c.config(v))
		for _, ext := range []string{"epub", "pdf", "typ", "docx", "odt"} {
			file := filepath.Join(dir, ext+v+"."+ext)
			args := []string{"manuscript", src, file, "--style", style}
			if style == "us" {
				// Exercise the resolved prefix independently of Org metadata parsing.
				args = append(args, "--attribution", "by")
			}
			if _, msg, err := officeRun(t, bin, dir, env, args...); err != nil {
				t.Fatalf("%s: %v %s", file, err, msg)
			}
			switch ext {
			case "epub":
				id := checkCreditEPUB(t, file, c.want(v == "true"))
				if identity != "" && id != identity {
					t.Errorf("metadata changed: %s to %s", identity, id)
				}
				identity = id
			case "typ":
				proseTool(t, "typst", "compile", "--font-path", "../../fonts", file, filepath.Join(dir, "typ"+v+".pdf"))
			case "docx", "odt":
				layout := checkNativeCredits(t, file, ext, c, v == "true" && !c.independent)
				if v == values[0] {
					baselineXML[ext] = layout
				} else if !changed || v == "false" {
					if !reflect.DeepEqual(layout, baselineXML[ext]) {
						t.Errorf("%s unexpected native layout change", file)
					}
					continue
				}
				if changed {
					officeFiles = append(officeFiles, file)
				}
			}
		}
	}
	for pair := range slices.Chunk(officeFiles, 2) {
		args := []string{"-env:UserInstallation=" + proseFileURL(filepath.Join(dir, "profile")), "--headless", "--convert-to", "pdf", "--outdir", dir}
		proseTool(t, "soffice", append(args, pair...)...)
	}
	for _, ext := range []string{"pdf", "typ", "docx", "odt"} {
		var baseline map[string]float64
		for _, v := range values {
			if (ext == "docx" || ext == "odt") && (!changed || v == "false" && v != values[0]) {
				continue
			}
			file := filepath.Join(dir, ext+v+".pdf")
			positions := checkCreditPDF(t, file, c, v == "true" && !c.independent)
			if baseline == nil {
				baseline = positions
				continue
			}
			for k, y := range positions {
				if math.Abs(y-baseline[k]) > 1 {
					t.Errorf("%s %s changed from %.2f to %.2f", file, k, baseline[k], y)
				}
			}
		}
	}
}

func checkNativeCredits(t *testing.T, file, ext string, c titleCase, swap bool) []*officeXML {
	t.Helper()
	pkg := prosePackage(t, file, ext)
	body := officeBody(t, pkg, ext)
	if c.want(swap) == nil && !strings.Contains(body.text(), "BodyProbe") {
		t.Errorf("%s missing body", file)
	}
	for _, marker := range []string{"TitleProbe", "WriterProbe", "CreditProbe"} {
		if !slices.Contains(c.want(swap), marker) && strings.Contains(strings.ToLower(body.text()), strings.ToLower(marker)) {
			t.Errorf("%s unexpected %s", file, marker)
		}
	}
	for _, key := range c.want(swap) {
		if key == "TitleProbe" {
			continue
		}
		marker := key
		if key == "WriterProbe" && ext == "docx" {
			marker = strings.ToUpper(key)
		}
		p := officeParagraph(t, body, marker)
		if key == "WriterProbe" && !strings.Contains(strings.ToLower(p.text()), "by writerprobe") {
			t.Errorf("%s missing editable byline", file)
		}
		if key == "CreditProbe" {
			layers := officeEffective(t, pkg, ext, p)
			if ext == "odt" {
				officeAssertEffective(t, layers, "text-properties", "font-style", "italic")
			} else if _, ok := officeEffectiveAttr(layers, "i", "val"); !ok {
				found := false
				for _, l := range layers {
					found = found || len(l.all("i")) > 0
				}
				if !found {
					t.Errorf("%s missing italic style", file)
				}
			}
		}
		if c.independent || len(c.want(swap)) < 3 {
			continue
		}
		before := proseParagraphSpace(t, pkg, ext, marker, "before")
		other := "CreditProbe"
		if key == "CreditProbe" {
			other = "WriterProbe"
			if ext == "docx" {
				other = strings.ToUpper(other)
			}
		}
		otherGap := proseParagraphSpace(t, pkg, ext, other, "before")
		if before <= 0 || (before < otherGap) != (key == c.want(swap)[1]) {
			t.Errorf("%s wrong %s spacing %.2f vs %.2f", file, key, before, otherGap)
		}
	}
	if ext == "odt" {
		// Embedded font declarations can be serialized in any order.
		return append([]*officeXML{pkg["content.xml"]}, pkg["styles.xml"].all("style")...)
	}
	return []*officeXML{pkg["word/document.xml"], pkg["word/styles.xml"]}
}

func checkCreditEPUB(t *testing.T, file string, want []string) string {
	t.Helper()
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	files := officeFontMembers(t, raw)
	op := officeParseXML(t, files["META-INF/container.xml"]).all("rootfile")[0].attr("full-path")
	pkg := officeParseXML(t, files[op])
	href := map[string]string{}
	for _, item := range pkg.all("item") {
		href[item.attr("id")] = path.Join(path.Dir(op), item.attr("href"))
	}
	var content string
	var hasBody bool
	for _, ref := range pkg.all("itemref") {
		name := href[ref.attr("idref")]
		page := officeParseXML(t, files[name])
		if want == nil && strings.Contains(page.text(), "BodyProbe") {
			hasBody = true
		}
		for _, section := range page.all("section") {
			if section.attr("id") != "folio-title" {
				continue
			}
			content += section.text()
			checkCreditStyles(t, files, name, page, section)
		}
	}
	last := -1
	for _, key := range want {
		at := strings.Index(content, key)
		if at <= last {
			t.Errorf("%s want %v, got %q", file, want, content)
		}
		last = at
	}
	for _, key := range []string{"TitleProbe", "CreditProbe", "WriterProbe", "by WriterProbe"} {
		n := 0
		if strings.Contains(strings.Join(want, " "), strings.TrimPrefix(key, "by ")) {
			n = 1
		}
		if strings.Count(content, key) != n {
			t.Errorf("%s want %d %s in %q", file, n, key, content)
		}
	}
	if want == nil && (content != "" || !hasBody) {
		t.Errorf("%s disabled title %q, body present %v", file, content, hasBody)
	}
	var fields []string
	for _, tag := range []string{"title", "creator", "language", "identifier"} {
		for _, el := range pkg.all(tag) {
			fields = append(fields, el.text())
		}
	}
	return strings.Join(fields, "/")
}

func checkCreditStyles(t *testing.T, files map[string][]byte, name string, page, section *officeXML) {
	t.Helper()
	var css string
	for _, link := range page.all("link") {
		css += string(files[path.Join(path.Dir(name), link.attr("href"))])
	}
	for _, div := range section.all("div") {
		role := div.attr("class")
		if strings.Contains(div.text(), "WriterProbe") && (role != "folio-author" || !strings.Contains(div.attr("style"), "uppercase")) {
			t.Errorf("author style %s", role)
		}
		if strings.Contains(div.text(), "CreditProbe") && role != "folio-subtitle" {
			t.Errorf("subtitle style %s", role)
		}
		if (role == "folio-author" || role == "folio-subtitle") && !strings.Contains(css, "."+role) {
			t.Errorf("missing linked CSS for %s", role)
		}
	}
}

func checkCreditPDF(t *testing.T, file string, c titleCase, swap bool) map[string]float64 {
	t.Helper()
	raw := proseTool(t, "pdftotext", "-f", "1", "-l", "1", "-bbox", file, "-")
	tree := officeParseXML(t, []byte(raw))
	y := map[string]float64{}
	for _, word := range tree.all("word") {
		key := strings.TrimSuffix(strings.ToLower(word.text()), ".")
		if !strings.HasSuffix(key, "probe") && key != "by" {
			continue
		}
		if _, ok := y[key]; ok {
			t.Errorf("%s duplicate %s", file, key)
		}
		val, err := strconv.ParseFloat(word.attr("yMin"), 64)
		if err != nil {
			t.Fatal(err)
		}
		y[key] = val
	}
	want := c.want(swap)
	if want == nil && y["bodyprobe"] == 0 {
		t.Errorf("%s missing body", file)
	}
	for _, key := range []string{"TitleProbe", "WriterProbe", "CreditProbe"} {
		if (y[strings.ToLower(key)] != 0) != strings.Contains(strings.Join(want, " "), key) {
			t.Errorf("%s want %v got %v", file, want, y)
		}
	}
	if y["by"] != y["writerprobe"] {
		t.Errorf("%s prefix mismatch %v", file, y)
	}
	if c.independent || len(want) < 2 || len(want) == 2 && want[0] == "TitleProbe" {
		return y
	}
	a, b := y[strings.ToLower(want[len(want)-2])], y[strings.ToLower(want[len(want)-1])]
	if a >= b || y["titleprobe"] >= a {
		t.Errorf("%s want %v got %v", file, want, y)
	}
	if c.long {
		if y["endprobe"] <= y["creditprobe"] || (!swap && y["endprobe"] >= b) {
			t.Errorf("%s wrapping %v", file, y)
		}
		return nil
	}
	if len(want) == 3 {
		return map[string]float64{"first": a - y["titleprobe"], "second": b - a}
	}
	return nil
}

func TestRT106_3TitleConfig(t *testing.T) {
	bin := officeBuild(t)
	for _, pair := range [][2]string{{"true", "false"}, {"false", "true"}, {`"wrong"`, "true"}} {
		dir := t.TempDir()
		proseSource(t, dir, "script.yaml", creditConfig+creditKey+pair[0]+"\n")
		first := strings.Replace(titleCase{}.source(false), "---\n", "---\n"+creditConfig+creditKey+pair[1]+"\n", 1)
		src := proseSource(t, dir, "input.md", first)
		next := proseSource(t, dir, "later.md", "## End\nText.\n")
		file := filepath.Join(dir, "book.pdf")
		if _, msg, err := officeRun(t, bin, dir, officeEnv(t, dir, nil), "manuscript", src, next, file); err != nil {
			t.Fatal(msg)
		}
		checkCreditPDF(t, file, titleCase{}, pair[1] == "true")
		writeAppFile(t, next, "---\n"+creditConfig+creditKey+pair[0]+"\n---\n## End\nText.\n")
		if _, msg, err := officeRun(t, bin, dir, officeEnv(t, dir, nil), "manuscript", src, next, file); err == nil || !strings.Contains(msg, "later.md") || !strings.Contains(msg, "first resolved manuscript input") {
			t.Errorf("later configuration: %v %s", err, msg)
		}
	}
	for i, value := range []string{`"true"`, "2", "null", "[]", "{}"} {
		for _, enabled := range []string{"false", "true"} {
			for _, dry := range []bool{false, true} {
				for _, exists := range []bool{false, true} {
					dir := t.TempDir()
					src := proseSource(t, dir, "book.md", titleCase{}.source(false))
					proseSource(t, dir, "script.yaml", creditConfig+"      enabled: "+enabled+"\n"+creditKey+value+"\n")
					target := filepath.Join(dir, "out."+[]string{"pdf", "docx", "odt", "epub"}[i%4])
					if exists {
						writeAppFile(t, target, "preserve")
					}
					args := []string{"manuscript", src, target}
					if dry {
						args = append(args, "--dry-run")
					}
					_, msg, err := officeRun(t, bin, dir, officeEnv(t, dir, nil), args...)
					if err == nil || !strings.Contains(msg, "folio.manuscript.title-page.author-before-subtitle") || !strings.Contains(msg, "boolean") {
						t.Errorf("invalid %s enabled=%s dry=%v: %v %s", value, enabled, dry, err, msg)
					}
					b, err := os.ReadFile(target)
					if exists && (err != nil || string(b) != "preserve") || !exists && !os.IsNotExist(err) {
						t.Errorf("changed %s", target)
					}
				}
			}
		}
	}
}
