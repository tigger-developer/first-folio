// ABOUTME: Resolves publisher-logo fields after the normal manuscript cascade.
// ABOUTME: Gates inactive configuration before interpreting asset settings.
package config

import (
	"fmt"
	"strings"
)

type PublisherLogo struct{ Path, Size, BottomOffset string }

func (c Config) PublisherLogo(mode Mode) (*PublisherLogo, error) {
	const key = "folio.publisher-logo"
	if mode == ModeManuscript && !c.Bool("folio.manuscript.title-page.enabled", true) {
		return nil, nil
	}
	val, ok := c.Get(key)
	if !ok || val == nil {
		return nil, nil
	}
	block, ok := val.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%s must be a mapping", key)
	}
	if v, ok := block["enabled"]; ok {
		enabled, ok := v.(bool)
		if !ok {
			return nil, fmt.Errorf("%s.enabled must be boolean", key)
		}
		if !enabled {
			return nil, nil
		}
	}
	if block["path"] == nil {
		return nil, nil
	}
	path, ok := block["path"].(string)
	if !ok {
		return nil, fmt.Errorf("%s.path must be a local image path", key)
	}
	if strings.TrimSpace(path) == "" {
		return nil, nil
	}
	if mode != ModeManuscript {
		return nil, fmt.Errorf("%s is unsupported in %s mode", key, mode)
	}
	logo := PublisherLogo{Path: path, Size: "30mm", BottomOffset: "0mm"}
	for k, v := range block {
		switch k {
		case "enabled", "path":
			continue
		case "size", "bottom-offset":
			s, ok := v.(string)
			if !ok {
				return nil, fmt.Errorf("%s.%s requires a length", key, k)
			}
			if k == "size" {
				logo.Size = s
			} else {
				logo.BottomOffset = s
			}
		default:
			return nil, fmt.Errorf("unknown field %s.%s", key, k)
		}
	}
	if _, err := coverLength(logo.Size, key+".size", "mm", true); err != nil {
		return nil, err
	}
	if _, err := coverLength(logo.BottomOffset, key+".bottom-offset", "mm", false); err != nil {
		return nil, err
	}
	return &logo, nil
}
