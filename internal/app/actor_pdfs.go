// ABOUTME: Declares the W085 actor-copy rendering and batch-publication boundary.
// ABOUTME: Production planning follows after the test-code checkpoint.
package app

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"github.com/tigger-developer/first-folio/internal/config"
	"github.com/tigger-developer/first-folio/internal/office"
	"github.com/tigger-developer/first-folio/internal/play"
	typstutil "github.com/tigger-developer/first-folio/internal/typst"
)

type actorOutput struct {
	Actor play.ActorPlan
	Path  string
}

type actorProjection struct {
	Primary string
	Plan    *play.ActorPlan
}

func planActorOutputs(directory, target string, actors []play.ActorPlan, create bool) ([]actorOutput, error) {
	info, err := os.Lstat(directory)
	missing := os.IsNotExist(err)
	if err != nil && !missing {
		return nil, fmt.Errorf("checking character PDF directory %s: %w", directory, err)
	}
	if err == nil && (info.Mode()&os.ModeSymlink != 0 || !info.IsDir()) {
		return nil, fmt.Errorf("character PDF directory %s must be a real directory, not a file or symlink", directory)
	}
	if missing && !create {
		return nil, fmt.Errorf("character PDF directory %s does not exist", directory)
	}
	stem := strings.TrimSuffix(filepath.Base(target), filepath.Ext(target))
	plans := append([]play.ActorPlan(nil), actors...)
	sort.Slice(plans, func(i, j int) bool {
		left, right := actorSlug(plans[i].Primary), actorSlug(plans[j].Primary)
		if left == right {
			return plans[i].Primary < plans[j].Primary
		}
		return left < right
	})
	seen := map[string]string{}
	outputs := make([]actorOutput, 0, len(plans))
	for _, actor := range plans {
		slug := actorSlug(actor.Primary)
		if slug == "" {
			return nil, fmt.Errorf("character %q produces an empty filename suffix", actor.Primary)
		}
		key := strings.ToUpper(slug)
		if prior := seen[key]; prior != "" {
			return nil, fmt.Errorf("characters %q and %q produce colliding filename suffix %q", prior, actor.Primary, slug)
		}
		seen[key] = actor.Primary
		path := filepath.Join(directory, stem+"-"+slug+".pdf")
		if targetInfo, statErr := os.Lstat(path); statErr == nil {
			if targetInfo.Mode()&os.ModeSymlink != 0 || !targetInfo.Mode().IsRegular() {
				return nil, fmt.Errorf("character PDF target %s must be regular, not a symlink or directory", path)
			}
		} else if !os.IsNotExist(statErr) {
			return nil, fmt.Errorf("checking character PDF target %s: %w", path, statErr)
		}
		outputs = append(outputs, actorOutput{Actor: actor, Path: path})
	}
	if missing && create {
		if err := os.Mkdir(directory, 0o755); err != nil {
			return nil, fmt.Errorf("creating character PDF directory %s: %w", directory, err)
		}
	}
	return outputs, nil
}

func actorSlug(value string) string {
	var output strings.Builder
	dash := false
	for _, current := range strings.ToLower(strings.TrimSpace(value)) {
		current = foldSlugRune(current)
		if unicode.IsLetter(current) || unicode.IsNumber(current) {
			if dash && output.Len() > 0 {
				output.WriteByte('-')
			}
			dash = false
			output.WriteRune(current)
		} else if unicode.IsSpace(current) || current == '-' || current == '_' {
			dash = true
		}
	}
	return strings.Trim(output.String(), "-")
}

func foldSlugRune(value rune) rune {
	for replacement, accented := range map[rune]string{
		'a': "àáâãäåāăą", 'c': "çćč", 'd': "ď", 'e': "èéêëēĕėęě",
		'i': "ìíîïĩīĭįı", 'n': "ñńň", 'o': "òóôõöøōŏő", 'r': "ř",
		's': "śšş", 't': "ť", 'u': "ùúûüũūŭůűų", 'y': "ýÿ", 'z': "žźż",
	} {
		if strings.ContainsRune(accented, value) {
			return replacement
		}
	}
	return value
}

func renderPlayTypstForActor(doc play.Document, cfg config.Config, format play.Format, actor actorProjection) (string, error) {
	return renderPlayTypstWithCoverActor(doc, cfg, format, nil, actor)
}

func renderCharacterPDFBatch(doc, castSource play.Document, cfg config.Config, format play.Format, source, target, directory string, stderr io.Writer) (resultErr error) {
	actors, err := play.BuildActorPlansWithCast(doc, castSource)
	if err != nil {
		return fmt.Errorf("planning character PDFs: %w", err)
	}
	if len(actors) == 0 {
		return fmt.Errorf("planning character PDFs: no individual characters found")
	}
	if err := office.CheckTarget([]string{source}, target); err != nil {
		return fmt.Errorf("ordinary PDF target: %w", err)
	}
	outputs, err := planActorOutputs(directory, target, actors, true)
	if err != nil {
		return err
	}
	cover, cleanup, err := prepareCoverForRender(cfg, source, stderr)
	if err != nil {
		return err
	}
	defer cleanup()
	typstDir := ""
	if cover != nil {
		typstDir = filepath.Dir(cover.SourcePath)
	}
	type stagedPDF struct{ temporary, target string }
	staged := make([]stagedPDF, 0, len(outputs)+1)
	defer func() {
		for _, item := range staged {
			_ = os.Remove(item.temporary)
		}
	}()
	variants := []struct {
		projection actorProjection
		target     string
	}{{target: target}}
	for index := range outputs {
		variants = append(variants, struct {
			projection actorProjection
			target     string
		}{actorProjection{Primary: outputs[index].Actor.Primary, Plan: &outputs[index].Actor}, outputs[index].Path})
	}
	for _, variant := range variants {
		sourceText, renderErr := renderPlayTypstWithCoverActor(doc, cfg, format, cover, variant.projection)
		if renderErr != nil {
			return fmt.Errorf("rendering %s: %w", variant.target, renderErr)
		}
		file, createErr := os.CreateTemp(filepath.Dir(variant.target), ".folio-character-*.pdf")
		if createErr != nil {
			return fmt.Errorf("staging %s: %w", variant.target, createErr)
		}
		temporary := file.Name()
		if closeErr := file.Close(); closeErr != nil {
			_ = os.Remove(temporary)
			return fmt.Errorf("staging %s: %w", variant.target, closeErr)
		}
		staged = append(staged, stagedPDF{temporary, variant.target})
		if compileErr := compileActorTypst(sourceText, temporary, typstDir); compileErr != nil {
			return fmt.Errorf("rendering %s: %w", variant.target, compileErr)
		}
	}
	var published []string
	for _, item := range staged {
		if err := os.Rename(item.temporary, item.target); err != nil {
			if len(published) > 0 {
				return fmt.Errorf("published %s; publishing %s: %w", strings.Join(published, ", "), item.target, err)
			}
			return fmt.Errorf("publishing %s: %w", item.target, err)
		}
		published = append(published, item.target)
	}
	return nil
}

func compileActorTypst(source, output, directory string) error {
	file, err := os.CreateTemp(directory, "folio-character-*.typ")
	if err != nil {
		return fmt.Errorf("creating temporary Typst source: %w", err)
	}
	path := file.Name()
	defer os.Remove(path)
	if _, err = file.WriteString(source); err != nil {
		_ = file.Close()
		return fmt.Errorf("writing temporary Typst source: %w", err)
	}
	if err = file.Close(); err != nil {
		return fmt.Errorf("closing temporary Typst source: %w", err)
	}
	return typstutil.Compile(path, output)
}
