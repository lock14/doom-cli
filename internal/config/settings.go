// Package config provides platform-idiomatic path resolution and user settings
// for doom-cli.
package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/lock14/doom-cli/internal/fsutil"
)

// AppConfig represents persistent user settings for doom-cli. User-defined
// engines, presets, and overrides live in <ConfigDir>/catalog.d/*.json.
type AppConfig struct {
	Theme         string   `json:"theme,omitempty"`
	NerdFonts     bool     `json:"nerd-fonts,omitempty"`
	WadsDir       string   `json:"wads-dir,omitempty"`
	WadsDirs      []string `json:"wads-dirs,omitempty"`
	BinDir        string   `json:"bin-dir,omitempty"`
	SoundFontsDir string   `json:"soundfonts-dir,omitempty"`

	nerdFontsSet bool
	extra        map[string]json.RawMessage
}

// HasNerdFonts reports whether nerd-fonts was explicitly configured in
// config.json or set via SetNerdFonts.
func (c *AppConfig) HasNerdFonts() bool {
	return c != nil && (c.NerdFonts || c.nerdFontsSet)
}

// SetNerdFonts updates NerdFonts and marks it as explicitly configured for
// persistence.
func (c *AppConfig) SetNerdFonts(v bool) {
	if c == nil {
		return
	}
	c.NerdFonts = v
	c.nerdFontsSet = true
}

var knownConfigKeys = map[string]bool{
	"theme":          true,
	"nerd-fonts":     true,
	"wads-dir":       true,
	"wads-dirs":      true,
	"bin-dir":        true,
	"soundfonts-dir": true,
}

// LoadConfig reads the user configuration file if present, returning defaults
// if not found. Unknown top-level JSON keys are preserved in memory so
// SaveConfig does not strip them.
func LoadConfig(paths *Paths) (*AppConfig, error) {
	cfg := &AppConfig{}
	if paths == nil || paths.ConfigFile == "" {
		return cfg, nil
	}

	data, err := os.ReadFile(paths.ConfigFile)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, fmt.Errorf("reading %s: %w", paths.ConfigFile, err)
	}

	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", paths.ConfigFile, err)
	}

	var rawMap map[string]json.RawMessage
	if err := json.Unmarshal(data, &rawMap); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", paths.ConfigFile, err)
	}
	for k, v := range rawMap {
		lowerKey := strings.ToLower(k)
		if lowerKey == "nerd-fonts" && !bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
			cfg.nerdFontsSet = true
		}
		if !knownConfigKeys[lowerKey] {
			if cfg.extra == nil {
				cfg.extra = make(map[string]json.RawMessage)
			}
			cfg.extra[k] = v
		}
	}

	return cfg, nil
}

// SaveConfig writes the user configuration file atomically, creating a
// timestamped backup when overwriting an existing file and preserving any
// unknown top-level keys.
func SaveConfig(paths *Paths, cfg *AppConfig) error {
	if paths == nil || paths.ConfigFile == "" {
		return nil
	}
	if cfg == nil {
		cfg = &AppConfig{}
	}

	merged := make(map[string]any, len(cfg.extra)+len(knownConfigKeys))
	for k, v := range cfg.extra {
		if !knownConfigKeys[strings.ToLower(k)] {
			merged[k] = v
		}
	}
	if cfg.Theme != "" {
		merged["theme"] = cfg.Theme
	}
	if cfg.NerdFonts || cfg.nerdFontsSet {
		merged["nerd-fonts"] = cfg.NerdFonts
	}
	if cfg.WadsDir != "" {
		merged["wads-dir"] = cfg.WadsDir
	}
	if len(cfg.WadsDirs) > 0 {
		merged["wads-dirs"] = cfg.WadsDirs
	}
	if cfg.BinDir != "" {
		merged["bin-dir"] = cfg.BinDir
	}
	if cfg.SoundFontsDir != "" {
		merged["soundfonts-dir"] = cfg.SoundFontsDir
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(merged); err != nil {
		return fmt.Errorf("encoding %s: %w", paths.ConfigFile, err)
	}

	if _, err := fsutil.WriteFileAtomic(paths.ConfigFile, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", paths.ConfigFile, err)
	}
	return nil
}

// ApplyConfigPaths applies non-empty directory overrides from cfg onto p.
func ApplyConfigPaths(p *Paths, cfg *AppConfig) {
	if p == nil || cfg == nil {
		return
	}
	if s := strings.TrimSpace(cfg.WadsDir); s != "" {
		p.WadsDir = s
	}
	if len(cfg.WadsDirs) > 0 {
		p.WadsDirs = append([]string(nil), cfg.WadsDirs...)
	}
	if s := strings.TrimSpace(cfg.BinDir); s != "" {
		p.SetBinDir(s)
	}
	if s := strings.TrimSpace(cfg.SoundFontsDir); s != "" {
		p.SetSoundFontsDir(s)
	}
}

// DirSource returns "config" when cfgVal is non-empty, or "default" otherwise.
func DirSource(cfgVal string) string {
	if strings.TrimSpace(cfgVal) != "" {
		return "config"
	}
	return "default"
}

// WadsDirsSource returns "config" when cfg defines one or more WadsDirs, or
// "default" otherwise.
func WadsDirsSource(cfg *AppConfig) string {
	if cfg != nil && len(cfg.WadsDirs) > 0 {
		return "config"
	}
	return "default"
}

// ResolveNerdFontsWithSource returns the effective nerd-fonts flag and its
// provenance ("config" or "default").
func ResolveNerdFontsWithSource(cfg *AppConfig) (bool, string) {
	if cfg != nil && cfg.HasNerdFonts() {
		return cfg.NerdFonts, "config"
	}
	return false, "default"
}
