// ABOUTME: Loads and deep-merges shared First Folio YAML configuration.
// ABOUTME: Provides dotted, boolean, font, and typed access for every mode.
package config

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	folio "github.com/tigger-developer/first-folio"
	"gopkg.in/yaml.v3"
)

type Mode string

const (
	ModeScript     Mode = "script"
	ModeLetter     Mode = "letter"
	ModeManuscript Mode = "manuscript"
)

type Options struct {
	Mode     Mode
	Home     string
	LocalDir string
	CLI      map[string]any
	// Source is supported document configuration, above local files and below CLI.
	Source map[string]any
}

type Config struct {
	SignatureFamilyExplicit bool
	SignatureLineFamilies   map[string]bool
	data                    map[string]any
	warnings                []string
}

func Load(opts Options) (Config, error) {
	if opts.Mode == "" {
		opts.Mode = ModeScript
	}
	base, err := readEmbedded("presets/british.yaml")
	if err != nil {
		return Config{}, err
	}

	globalDir := filepath.Join(opts.Home, ".config", "first-folio")
	globalPath := filepath.Join(globalDir, "script.yaml")
	global, globalLoaded, err := readOptional(globalPath)
	if err != nil {
		return Config{}, err
	}
	// #20: walk upward from LocalDir looking for script.yaml, bounded at the
	// user's home directory. This lets a manuscript with subdirectory inputs
	// (e.g. `folio manuscript 'part?/ch??.md' out.pdf` where the first input
	// resolves to `part0/ch00.md`) still discover the project-root script.yaml.
	// The nearest hit wins -- no merging of multiple walked files.
	localScriptPath := findScriptYAML(opts.LocalDir, opts.Home)
	local, localLoaded, err := readOptional(localScriptPath)
	if err != nil {
		return Config{}, err
	}
	style := selectStyle(opts.Mode, global, local, opts.Source, opts.CLI)

	name := ""
	switch style {
	case "us":
		name = "presets/us.yaml"
	case "screenplay":
		if opts.Mode != ModeManuscript {
			name = "presets/screenplay.yaml"
		}
	}
	if name != "" {
		override, err := readEmbedded(name)
		if err != nil {
			return Config{}, err
		}
		deepMerge(base, override)
	}

	base = monospaceLayer(runningMatterLayer(base, opts.Mode), opts.Mode)
	warnings := []string{}
	warningSeen := map[string]bool{}
	quoteOrigins := map[string]string{}
	warnLoadedFile := func(path string, loaded bool) {
		if opts.Mode != ModeManuscript || !loaded {
			return
		}
		resolved, err := filepath.Abs(path)
		if err != nil {
			resolved = path
		}
		warnings = append(warnings, fmt.Sprintf("loaded YAML file %q into manuscript configuration cascade.", resolved))
	}
	mergeLayer := func(layer map[string]any) {
		next := monospaceLayer(runningMatterLayer(layer, opts.Mode), opts.Mode)
		notices := legacyMonospaceWarnings(layer)
		if opts.Mode == ModeManuscript {
			notices = append(notices, legacyRunningMatterWarnings(layer)...)
			notices = append(notices, projectQuotes(next, quoteOrigins)...)
		}
		for _, warning := range notices {
			if !warningSeen[warning] {
				warnings = append(warnings, warning)
				warningSeen[warning] = true
			}
		}
		projectMargins(base, next, opts.Mode)
		deepMerge(base, next)
	}
	mergeFile := func(path string) error {
		layer, loaded, err := readOptional(path)
		if err != nil {
			return err
		}
		mergeLayer(layer)
		warnLoadedFile(path, loaded)
		return nil
	}
	mergeLayer(global)
	warnLoadedFile(globalPath, globalLoaded)
	if err := mergeFile(filepath.Join(globalDir, "script-"+styleSuffix(style)+".yaml")); err != nil {
		return Config{}, err
	}
	mergeLayer(local)
	warnLoadedFile(localScriptPath, localLoaded)
	if localScriptPath != "" {
		if err := mergeFile(filepath.Join(filepath.Dir(localScriptPath), "script-"+styleSuffix(style)+".yaml")); err != nil {
			return Config{}, err
		}
	}
	// Source-document configuration is more specific than shared local YAML.
	// CLI values remain the final and highest-priority layer.
	mergeLayer(opts.Source)
	mergeLayer(cliLayer(base, opts.CLI))
	if _, ok := (Config{data: base}).Get("folio.folio"); ok {
		warnings = append(warnings, "unrecognised block folio.folio; move its fields directly under folio")
	}
	setPath(base, "folio.style", style)
	if opts.Mode == ModeManuscript {
		setPath(base, "folio.manuscript.style", style)
	}
	if opts.Mode == ModeScript {
		for _, field := range []string{"enabled", "skip-header", "skip-footer"} {
			path := "folio.title-page." + field
			value, _ := (Config{data: base}).Get(path)
			if _, ok := value.(bool); !ok {
				return Config{}, fmt.Errorf("%s must be a boolean; got %#v", path, value)
			}
		}
	}
	if opts.Mode != ModeManuscript {
		if _, err := (Config{data: base}).PublisherLogo(opts.Mode); err != nil {
			return Config{}, err
		}
	}
	if opts.Mode != ModeManuscript {
		if _, _, err := (Config{data: base}).CoverImage(); err != nil {
			return Config{}, err
		}
	}
	if opts.Mode != ModeLetter {
		if err := validateRunningMatter(base); err != nil {
			return Config{}, err
		}
	}
	if err := validateMargins(base, opts.Mode); err != nil {
		return Config{}, err
	}
	unresolved := Config{data: base}
	if opts.Mode == ModeManuscript {
		const key = "folio.manuscript.title-page.author-before-subtitle"
		if value, present := unresolved.Get(key); present {
			if _, ok := value.(bool); !ok {
				return Config{}, fmt.Errorf("%s must be a boolean", key)
			}
		}
	}
	families := map[string]bool{}
	_, explicit := unresolved.Get("folio.manuscript.signature.font.family")
	if opts.Mode == ModeManuscript {
		if err := validateBlockSettings(unresolved, quoteOrigins); err != nil {
			return Config{}, err
		}
		raw, _ := unresolved.Get("folio.manuscript.signature")
		block, ok := raw.(map[string]any)
		if !ok {
			return Config{}, fmt.Errorf("folio.manuscript.signature must be a mapping")
		}
		for k, v := range block {
			switch k {
			case "align", "font":
			case "name", "tagline":
				line, ok := v.(map[string]any)
				if !ok || len(line) != 1 || line["font"] == nil {
					return Config{}, fmt.Errorf("folio.manuscript.signature.%s requires only a font mapping", k)
				}
				_, families[k] = unresolved.Get("folio.manuscript.signature." + k + ".font.family")
			case "space-before", "space-after", "indent":
				s, _ := v.(string)
				if k == "indent" && strings.HasSuffix(s, "%") {
					limit := 100
					if align, _ := block["align"].(string); strings.TrimSpace(align) == "center" {
						limit = 50
					}
					n, err := strconv.ParseFloat(strings.TrimSuffix(s, "%"), 64)
					if err != nil || !stretchRE.MatchString(s) || n >= float64(limit) {
						return Config{}, fmt.Errorf("folio.manuscript.signature.indent must be a percentage from 0%% to less than %d%% for this alignment", limit)
					}
					continue
				}
				if !fontSizeRE.MatchString(s) || math.IsInf(numericPart(s), 0) {
					return Config{}, fmt.Errorf("folio.manuscript.signature.%s must be a non-negative length", k)
				}
			default:
				return Config{}, fmt.Errorf("folio.manuscript.signature.%s is not supported", k)
			}
		}
	}
	if err := validateFonts(base, opts.Mode); err != nil {
		return Config{}, err
	}
	if err := validateAlignments(base, opts.Mode); err != nil {
		return Config{}, err
	}
	if opts.Mode == ModeManuscript {
		value, _ := (Config{data: base}).Get("folio.manuscript.hyphenation")
		switch value {
		case true, false, "auto", "true", "false":
		default:
			return Config{}, fmt.Errorf("folio.manuscript.hyphenation must be true, false, or auto; got %#v", value)
		}
	}
	return Config{data: base, warnings: warnings, SignatureFamilyExplicit: explicit, SignatureLineFamilies: families}, nil
}

func (c Config) Get(path string) (any, bool) {
	var node any = c.data
	for _, part := range strings.Split(path, ".") {
		mapping, ok := node.(map[string]any)
		if !ok {
			return nil, false
		}
		node, ok = mapping[part]
		if !ok {
			return nil, false
		}
	}
	return node, true
}

func (c Config) String(path string, fallback string) string {
	value, ok := c.Get(path)
	if !ok || value == nil {
		return fallback
	}
	return fmt.Sprint(value)
}

func (c Config) Bool(path string, fallback bool) bool {
	value, ok := c.Get(path)
	if !ok {
		return fallback
	}
	switch typed := value.(type) {
	case bool:
		return typed
	case string:
		parsed, err := strconv.ParseBool(strings.ToLower(typed))
		if err == nil {
			return parsed
		}
	}
	return fallback
}

func (c Config) Decode(target any) error {
	raw, err := yaml.Marshal(c.data)
	if err != nil {
		return fmt.Errorf("serializing merged config: %w", err)
	}
	if err := yaml.Unmarshal(raw, target); err != nil {
		return fmt.Errorf("decoding merged config: %w", err)
	}
	return nil
}

func readEmbedded(name string) (map[string]any, error) {
	raw, err := folio.Assets.ReadFile(name)
	if err != nil {
		return nil, fmt.Errorf("loading embedded config %s: %w", name, err)
	}
	return parseYAML(name, raw)
}

// findScriptYAML walks upward from startDir looking for a script.yaml file.
// Returns the absolute path of the nearest match, or "" if none is found before
// crossing the home boundary (or reaching the filesystem root). startDir="" or
// home="" short-circuits to a same-directory-only lookup for the given startDir.
// The home boundary prevents unrelated reads from parent projects, /etc, or
// other users' home directories.
func findScriptYAML(startDir, home string) string {
	if startDir == "" {
		return ""
	}
	abs, err := filepath.Abs(startDir)
	if err != nil {
		return ""
	}
	homeAbs, _ := filepath.Abs(home)
	dir := abs
	for {
		candidate := filepath.Join(dir, "script.yaml")
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		// Stop before crossing the home boundary (but allow the home dir itself
		// to be checked, since a manuscript project rooted at $HOME is valid).
		if homeAbs != "" && dir == homeAbs {
			return ""
		}
		dir = parent
	}
}

func readOptional(path string) (map[string]any, bool, error) {
	if path == "" {
		return nil, false, nil
	}
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("reading config %s: %w", path, err)
	}
	layer, err := parseYAML(path, raw)
	return layer, err == nil, err
}

func parseYAML(name string, raw []byte) (map[string]any, error) {
	data := map[string]any{}
	if err := yaml.Unmarshal(raw, &data); err != nil {
		return nil, fmt.Errorf("cannot parse YAML %s: %w", name, err)
	}
	// Older British preset copies have a bare code-block key containing
	// comments only. Distinguish that omission from an explicit null.
	ms, _ := (Config{data: data}).Get("folio.manuscript")
	if block, ok := ms.(map[string]any); ok {
		if v, present := block["code-block"]; present && v == nil && bareCodeBlock(raw) {
			delete(block, "code-block")
		}
	}
	return data, nil
}

func bareCodeBlock(raw []byte) bool {
	var doc yaml.Node
	if yaml.Unmarshal(raw, &doc) != nil || len(doc.Content) != 1 {
		return false
	}
	node := doc.Content[0]
	for _, key := range []string{"folio", "manuscript", "code-block"} {
		if node.Kind != yaml.MappingNode {
			return false
		}
		var child *yaml.Node
		for i := 0; i < len(node.Content); i += 2 {
			if node.Content[i].Value == key {
				child = node.Content[i+1]
				break
			}
		}
		if child == nil {
			return false
		}
		node = child
	}
	return node.Kind == yaml.ScalarNode && node.Tag == "!!null" && node.Value == "" && node.Style == 0
}

func deepMerge(base map[string]any, overlay map[string]any) {
	for key, value := range overlay {
		if child, ok := value.(map[string]any); ok {
			if existing, ok := base[key].(map[string]any); ok {
				deepMerge(existing, child)
				continue
			}
		}
		base[key] = value
	}
}

func selectStyle(mode Mode, configs ...map[string]any) string {
	style := "british"
	for _, data := range configs[:len(configs)-1] {
		cfg := Config{data: data}
		if value := cfg.String("folio.style", ""); value != "" {
			style = normalizeStyle(value)
		}
		if mode == ModeManuscript {
			if value := cfg.String("folio.manuscript.style", ""); value != "" {
				style = normalizeStyle(value)
			}
		}
	}
	cli := configs[len(configs)-1]
	if value, ok := cli["style"]; ok && value != nil && strings.TrimSpace(fmt.Sprint(value)) != "" {
		style = normalizeStyle(fmt.Sprint(value))
	}
	return style
}

func normalizeStyle(style string) string {
	switch strings.ToLower(style) {
	case "us", "american":
		return "us"
	case "uk", "british":
		return "british"
	case "screenplay":
		return "screenplay"
	default:
		return strings.ToLower(style)
	}
}

func styleSuffix(style string) string {
	return style
}

// cliLayer preserves the existing flag contract while allowing running-matter
// aliases to be normalized at CLI precedence rather than against merged data.
func cliLayer(base map[string]any, values map[string]any) map[string]any {
	layer := map[string]any{}
	for key, value := range values {
		if key == "style" || value == nil {
			continue
		}
		path := "folio." + key
		switch key {
		case "font":
			path = "folio.font.family"
		case "font-size":
			path = "folio.font.size"
		default:
			if _, ok := (Config{data: base}).Get(path); !ok {
				continue
			}
		}
		setPath(layer, path, value)
	}
	return layer
}

func setPath(data map[string]any, path string, value any) {
	parts := strings.Split(path, ".")
	node := data
	for _, part := range parts[:len(parts)-1] {
		child, ok := node[part].(map[string]any)
		if !ok {
			child = map[string]any{}
			node[part] = child
		}
		node = child
	}
	node[parts[len(parts)-1]] = value
}
