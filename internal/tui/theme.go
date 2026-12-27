// Package tui provides terminal styling, theming, and interactive launcher
// views.
package tui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/lock14/doom-cli/internal/fsutil"
)

const maxThemeFileBytes = 256 << 10

var reHexColor = regexp.MustCompile(`^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$`)

// Theme defines the semantic color palette for the launcher TUI.
type Theme struct {
	Name           string
	Description    string
	Type           string // "ANSI-16" or "TrueColor"
	BrandCap       lipgloss.TerminalColor
	BrandText      lipgloss.TerminalColor
	BrandBg        lipgloss.TerminalColor
	StatsCap       lipgloss.TerminalColor
	StatsText      lipgloss.TerminalColor
	StatsBg        lipgloss.TerminalColor
	Prompt         lipgloss.TerminalColor
	CursorBar      lipgloss.TerminalColor
	CursorText     lipgloss.TerminalColor
	BorderActive   lipgloss.TerminalColor
	BorderInactive lipgloss.TerminalColor
	TitleActive    lipgloss.TerminalColor
	TitleInactive  lipgloss.TerminalColor
	Label          lipgloss.TerminalColor
	Keycap         lipgloss.TerminalColor
	KeyDesc        lipgloss.TerminalColor
	TagDSDA        lipgloss.TerminalColor
	TagUZDoom      lipgloss.TerminalColor
	StatusReady    lipgloss.TerminalColor
	StatusMissing  lipgloss.TerminalColor
	Muted          lipgloss.TerminalColor
}

// ThemeStyles holds pre-compiled lipgloss.Style instances derived from a Theme.
type ThemeStyles struct {
	BrandCap         lipgloss.Style
	BrandBody        lipgloss.Style
	StatsCap         lipgloss.Style
	StatsBody        lipgloss.Style
	FilterPrompt     lipgloss.Style
	CursorBar        lipgloss.Style
	CursorText       lipgloss.Style
	BoxActive        lipgloss.Style
	BoxInactive      lipgloss.Style
	BorderFgActive   lipgloss.Style
	BorderFgInactive lipgloss.Style
	TitleActive      lipgloss.Style
	TitleInactive    lipgloss.Style
	Label            lipgloss.Style
	ValueBold        lipgloss.Style
	KeyHelpKey       lipgloss.Style
	KeyHelpDesc      lipgloss.Style
	Bullet           lipgloss.Style
	TagDSDA          lipgloss.Style
	TagUZDoom        lipgloss.Style
	StatusReady      lipgloss.Style
	StatusMissing    lipgloss.Style
	Placeholder      lipgloss.Style
	Help             lipgloss.Style
}

// CustomThemeFile defines the JSON serialization format for user-authored
// custom theme files.
type CustomThemeFile struct {
	Name           string `json:"name"`
	Description    string `json:"description"`
	BrandCap       string `json:"brand-cap,omitempty"`
	BrandText      string `json:"brand-text,omitempty"`
	BrandBg        string `json:"brand-bg,omitempty"`
	StatsCap       string `json:"stats-cap,omitempty"`
	StatsText      string `json:"stats-text,omitempty"`
	StatsBg        string `json:"stats-bg,omitempty"`
	Prompt         string `json:"prompt,omitempty"`
	CursorBar      string `json:"cursor-bar,omitempty"`
	CursorText     string `json:"cursor-text,omitempty"`
	BorderActive   string `json:"border-active,omitempty"`
	BorderInactive string `json:"border-inactive,omitempty"`
	TitleActive    string `json:"title-active,omitempty"`
	TitleInactive  string `json:"title-inactive,omitempty"`
	Label          string `json:"label,omitempty"`
	Keycap         string `json:"keycap,omitempty"`
	KeyDesc        string `json:"key-desc,omitempty"`
	TagDSDA        string `json:"tag-dsda,omitempty"`
	TagUZDoom      string `json:"tag-uzdoom,omitempty"`
	StatusReady    string `json:"status-ready,omitempty"`
	StatusMissing  string `json:"status-missing,omitempty"`
	Muted          string `json:"muted,omitempty"`
}

// CompileStyles constructs pre-compiled lipgloss.Style instances from a Theme.
func CompileStyles(t Theme) ThemeStyles {
	statusMissing := lipgloss.NewStyle().Foreground(t.StatusMissing).Bold(true)
	borderFgInactive := lipgloss.NewStyle().Foreground(t.BorderInactive)
	titleInactive := lipgloss.NewStyle().Foreground(t.TitleInactive)
	if strings.EqualFold(t.Name, "monochrome") {
		statusMissing = statusMissing.Reverse(true)
		borderFgInactive = borderFgInactive.Faint(true)
		titleInactive = titleInactive.Faint(true)
	}
	return ThemeStyles{
		BrandCap:     lipgloss.NewStyle().Foreground(t.BrandCap),
		BrandBody:    lipgloss.NewStyle().Background(t.BrandBg).Foreground(t.BrandText).Bold(true),
		StatsCap:     lipgloss.NewStyle().Foreground(t.StatsCap),
		StatsBody:    lipgloss.NewStyle().Background(t.StatsBg).Foreground(t.StatsText).Bold(true),
		FilterPrompt: lipgloss.NewStyle().Foreground(t.Prompt).Bold(true),
		CursorBar:    lipgloss.NewStyle().Foreground(t.CursorBar).Bold(true),
		CursorText:   lipgloss.NewStyle().Foreground(t.CursorText).Bold(true),
		BoxActive: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(t.BorderActive).
			Padding(0, 1),
		BoxInactive: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(t.BorderInactive).
			Padding(0, 1),
		BorderFgActive:   lipgloss.NewStyle().Foreground(t.BorderActive),
		BorderFgInactive: borderFgInactive,
		TitleActive:      lipgloss.NewStyle().Foreground(t.TitleActive).Bold(true),
		TitleInactive:    titleInactive,
		Label:            lipgloss.NewStyle().Foreground(t.Label).Bold(true),
		ValueBold:        lipgloss.NewStyle().Bold(true),
		KeyHelpKey:       lipgloss.NewStyle().Foreground(t.Keycap).Bold(true),
		KeyHelpDesc:      lipgloss.NewStyle().Foreground(t.KeyDesc),
		Bullet:           lipgloss.NewStyle().Foreground(t.Muted),
		TagDSDA:          lipgloss.NewStyle().Foreground(t.TagDSDA),
		TagUZDoom:        lipgloss.NewStyle().Foreground(t.TagUZDoom),
		StatusReady:      lipgloss.NewStyle().Foreground(t.StatusReady).Bold(true),
		StatusMissing:    statusMissing,
		Placeholder:      lipgloss.NewStyle().Foreground(t.Muted),
		Help:             lipgloss.NewStyle().Foreground(t.Muted),
	}
}

// ValidateThemeFile verifies that path points to a readable, valid JSON
// custom theme file within the size limit.
func ValidateThemeFile(path string) error {
	_, err := LoadThemeFile(path)
	return err
}

// LoadThemeFile parses a JSON custom theme file, falling back to ClassicTheme
// for missing properties.
func LoadThemeFile(path string) (Theme, error) {
	f, err := os.Open(path)
	if err != nil {
		return Theme{}, fmt.Errorf("reading theme file: %w", err)
	}
	defer f.Close()

	fi, err := f.Stat()
	if err != nil {
		return Theme{}, fmt.Errorf("reading theme file: %w", err)
	}
	if !fi.Mode().IsRegular() {
		return Theme{}, fmt.Errorf("theme path %q is not a regular file", path)
	}
	data, err := io.ReadAll(io.LimitReader(f, maxThemeFileBytes+1))
	if err != nil {
		return Theme{}, fmt.Errorf("reading theme file: %w", err)
	}
	if len(data) > maxThemeFileBytes {
		return Theme{}, fmt.Errorf("theme file %q exceeds maximum size (%d bytes)", path, maxThemeFileBytes)
	}

	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	dec := json.NewDecoder(bytes.NewReader(bytes.TrimSpace(data)))
	dec.DisallowUnknownFields()

	var c CustomThemeFile
	if err := dec.Decode(&c); err != nil {
		return Theme{}, fmt.Errorf("parsing theme JSON: %w", err)
	}
	if tok, tailErr := dec.Token(); tailErr != io.EOF {
		return Theme{}, fmt.Errorf("parsing theme JSON: unexpected trailing token %v", tok)
	}

	theme := ClassicTheme
	if c.Name != "" {
		theme.Name = c.Name
	} else {
		theme.Name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	if c.Description != "" {
		theme.Description = c.Description
	} else {
		theme.Description = "Custom user theme"
	}
	theme.Type = "Custom"

	colorFields := []struct {
		target *lipgloss.TerminalColor
		name   string
		val    string
	}{
		{&theme.BrandCap, "brand-cap", c.BrandCap},
		{&theme.BrandText, "brand-text", c.BrandText},
		{&theme.BrandBg, "brand-bg", c.BrandBg},
		{&theme.StatsCap, "stats-cap", c.StatsCap},
		{&theme.StatsText, "stats-text", c.StatsText},
		{&theme.StatsBg, "stats-bg", c.StatsBg},
		{&theme.Prompt, "prompt", c.Prompt},
		{&theme.CursorBar, "cursor-bar", c.CursorBar},
		{&theme.CursorText, "cursor-text", c.CursorText},
		{&theme.BorderActive, "border-active", c.BorderActive},
		{&theme.BorderInactive, "border-inactive", c.BorderInactive},
		{&theme.TitleActive, "title-active", c.TitleActive},
		{&theme.TitleInactive, "title-inactive", c.TitleInactive},
		{&theme.Label, "label", c.Label},
		{&theme.Keycap, "keycap", c.Keycap},
		{&theme.KeyDesc, "key-desc", c.KeyDesc},
		{&theme.TagDSDA, "tag-dsda", c.TagDSDA},
		{&theme.TagUZDoom, "tag-uzdoom", c.TagUZDoom},
		{&theme.StatusReady, "status-ready", c.StatusReady},
		{&theme.StatusMissing, "status-missing", c.StatusMissing},
		{&theme.Muted, "muted", c.Muted},
	}
	for _, cf := range colorFields {
		if err := assignColor(cf.target, cf.val); err != nil {
			return Theme{}, fmt.Errorf("parsing theme JSON: field %q: %w", cf.name, err)
		}
	}

	return theme, nil
}

func isValidColorValue(val string) bool {
	if reHexColor.MatchString(val) {
		return true
	}
	n, err := strconv.Atoi(val)
	return err == nil && n >= 0 && n <= 255
}

func assignColor(target *lipgloss.TerminalColor, val string) error {
	if val == "" {
		return nil
	}
	if !isValidColorValue(val) {
		return fmt.Errorf("invalid color %q (expected #RGB, #RRGGBB, or ANSI 0..255)", val)
	}
	*target = lipgloss.Color(val)
	return nil
}

// ResolveTheme resolves a Theme from configTheme across built-in themes and
// custom JSON files.
func ResolveTheme(configTheme, themesDir string) Theme {
	candidate := strings.TrimSpace(configTheme)
	if candidate == "" {
		return ClassicTheme
	}

	if t, ok := GetBuiltinTheme(candidate); ok {
		return t
	}

	if strings.HasSuffix(strings.ToLower(candidate), ".json") {
		if t, err := LoadThemeFile(candidate); err == nil {
			return t
		}
	}

	if themesDir != "" {
		if themePath, joinErr := fsutil.SafeJoin(themesDir, candidate+".json"); joinErr == nil {
			if t, err := LoadThemeFile(themePath); err == nil {
				return t
			}
		}
	}

	return ClassicTheme
}

// ListCustomThemes returns all valid custom JSON themes in themesDir that do
// not shadow built-in theme names, ordered by filename.
func ListCustomThemes(themesDir string) []Theme {
	if strings.TrimSpace(themesDir) == "" {
		return nil
	}
	entries, err := os.ReadDir(themesDir)
	if err != nil {
		return nil
	}
	var custom []Theme
	seen := make(map[string]bool)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".json") {
			continue
		}
		t, loadErr := LoadThemeFile(filepath.Join(themesDir, entry.Name()))
		if loadErr != nil {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(t.Name))
		if key == "" || seen[key] {
			continue
		}
		if _, isBuiltin := GetBuiltinTheme(key); isBuiltin {
			continue
		}
		seen[key] = true
		custom = append(custom, t)
	}
	return custom
}

// RenderBrandPill renders the DOOM badge using this theme's brand styles. If
// nerdFonts is true, it renders Powerlevel10k rounded capsule ends ( and ).
// Otherwise, it renders a universal solid rectangular badge.
func (s ThemeStyles) RenderBrandPill(nerdFonts bool) string {
	if nerdFonts {
		return renderCapsule(s.BrandCap, s.BrandBody, " DOOM ")
	}
	return s.BrandBody.Render(" DOOM ")
}

// RenderStatsPill renders the preset count badge using this theme's stats
// styles.
func (s ThemeStyles) RenderStatsPill(count, total int, nerdFonts bool) string {
	text := fmt.Sprintf(" %d / %d presets ", count, total)
	if nerdFonts {
		return renderCapsule(s.StatsCap, s.StatsBody, text)
	}
	return s.StatsBody.Render(text)
}

// RenderScrollPill renders the scroll percentage badge for the README viewer.
func (s ThemeStyles) RenderScrollPill(percent float64, nerdFonts bool) string {
	pct := int(percent * 100)
	pctText := fmt.Sprintf(" %d%% ", pct)
	if pct <= 0 {
		pctText = " Top "
	} else if pct >= 100 {
		pctText = " End "
	}
	if nerdFonts {
		return renderCapsule(s.StatsCap, s.StatsBody, pctText)
	}
	return s.StatsBody.Render(pctText)
}

// FormatKeyHelp renders two-tone keycap help instructions.
func (s ThemeStyles) FormatKeyHelp(items []keyHelp) string {
	var parts []string
	for _, item := range items {
		parts = append(parts, s.KeyHelpKey.Render(item.key)+" "+s.KeyHelpDesc.Render(item.desc))
	}
	sep := s.Bullet.Render("  •  ")
	return "\n\n" + strings.Join(parts, sep)
}
