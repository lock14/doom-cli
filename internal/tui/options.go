package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/lock14/doom-cli/internal/catalog"
	"github.com/lock14/doom-cli/internal/engine"
)

func (m model) availableEngines() []catalog.EngineConfig {
	seen := make(map[string]catalog.EngineConfig)
	if m.catalog != nil {
		for k, e := range m.catalog.Engines {
			seen[strings.ToLower(k)] = e
		}
	}
	for _, builtinID := range []string{"dsda-doom", "uzdoom"} {
		if _, exists := seen[builtinID]; !exists {
			if eng, ok := m.catalog.FindEngine(builtinID); ok {
				seen[builtinID] = eng
			}
		}
	}

	var out []catalog.EngineConfig
	for _, firstID := range []string{"dsda-doom", "uzdoom"} {
		if eng, ok := seen[firstID]; ok {
			out = append(out, eng)
			delete(seen, firstID)
		}
	}
	var restKeys []string
	for k := range seen {
		restKeys = append(restKeys, k)
	}
	sort.Strings(restKeys)
	for _, k := range restKeys {
		out = append(out, seen[k])
	}
	return out
}

func (m *model) openLaunchOptions() tea.Cmd {
	if len(m.filtered) == 0 || m.cursor < 0 || m.cursor >= len(m.filtered) {
		return nil
	}
	m.input.Blur()
	cur := m.filtered[m.cursor]
	catDir := m.catalogDir()

	base, ov, err := catalog.LoadPresetBaseAndOverride(catDir, cur.ID)
	if m.baseCatalog != nil {
		if bp, findErr := m.baseCatalog.FindExact(cur.ID); findErr == nil && bp != nil && !bp.Overridden {
			baseCopy := clonePresetShallowSlices(*bp)
			base = &baseCopy
		}
	}
	if err != nil || base == nil {
		baseCopy := clonePresetShallowSlices(cur)
		base = &baseCopy
	}
	if ov == nil && catDir != "" {
		ovPath := filepath.Join(catDir, fmt.Sprintf("override.preset.%s.json", base.ID))
		if raw, readErr := os.ReadFile(ovPath); readErr == nil {
			if ent, decErr := catalog.DecodeEntity(raw); decErr == nil && ent.Override != nil {
				ov = ent.Override
			}
		}
	}

	engines := m.availableEngines()
	engineIdx := 0
	activeEngine := cur.Engine
	if ov != nil && ov.Set != nil && ov.Set.Engine != nil && *ov.Set.Engine != "" {
		activeEngine = *ov.Set.Engine
	}
	for i, e := range engines {
		if strings.EqualFold(e.ID, activeEngine) {
			engineIdx = i
			break
		}
	}

	var includedNorm, excludedNorm map[string]bool
	if ov != nil {
		includedNorm = fileNormSet(ov.IncludeFiles)
		excludedNorm = fileNormSet(ov.ExcludeFiles)
	}

	var optFiles []optionalFileToggle
	for _, f := range base.Files {
		if !f.Optional {
			continue
		}
		isExcluded := matchesFileNorm(excludedNorm, f.Name)
		isIncluded := matchesFileNorm(includedNorm, f.Name)
		enabled := !isExcluded
		if f.Disabled {
			enabled = isIncluded && !isExcluded
		}
		optFiles = append(optFiles, optionalFileToggle{
			spec:    f,
			enabled: enabled,
		})
	}

	warpInput := textinput.New()
	warpInput.Prompt = ""
	warpInput.Placeholder = "01 or 1 1"
	setPlaceholderStyle(&warpInput, m.styles.Placeholder)
	warpInput.CharLimit = 16
	warpInput.SetWidth(20)

	extraInput := textinput.New()
	extraInput.Prompt = ""
	extraInput.Placeholder = "Additional flags..."
	setPlaceholderStyle(&extraInput, m.styles.Placeholder)
	extraInput.CharLimit = 120
	extraInput.SetWidth(40)

	state := &launchOptionsState{
		presetID:      base.ID,
		presetName:    base.Name,
		base:          *base,
		existingOv:    ov,
		engines:       engines,
		engineIdx:     engineIdx,
		warpInput:     warpInput,
		complevelOpts: append([]spinOption(nil), complevelOptions...),
		optionalFiles: optFiles,
		extraInput:    extraInput,
		focusIdx:      0,
	}

	var overrideArgs []string
	if ov != nil {
		if ov.Set != nil && ov.Set.Args != nil {
			overrideArgs = append(overrideArgs, (*ov.Set.Args)...)
		}
		overrideArgs = append(overrideArgs, ov.AppendArgs...)
	} else if len(cur.Args) > len(base.Args) {
		overrideArgs = cur.Args[len(base.Args):]
	}
	state.parseArgsIntoFields(overrideArgs)
	if ov != nil {
		if ov.Set != nil && ov.Set.Complevel != nil {
			valStr := strconv.Itoa(*ov.Set.Complevel)
			matched := false
			for idx, opt := range state.complevelOpts {
				if opt.value == valStr {
					state.complevelIdx = idx
					matched = true
					break
				}
			}
			if !matched && *ov.Set.Complevel >= 0 {
				state.complevelOpts = append(state.complevelOpts, spinOption{
					value: valStr,
					label: catalog.ComplevelLabel(*ov.Set.Complevel),
				})
				state.complevelIdx = len(state.complevelOpts) - 1
			}
		}
		engKey := strings.ToLower(state.selectedEngine().ID)
		for k, slice := range ov.AppendEngineArgs {
			if strings.EqualFold(k, engKey) && containsFlag(slice, "-solonet") {
				state.soloNet = true
			}
		}
		if ov.Set != nil && ov.Set.EngineArgs != nil {
			for k, slice := range *ov.Set.EngineArgs {
				if strings.EqualFold(k, engKey) && containsFlag(slice, "-solonet") {
					state.soloNet = true
					state.soloNetFromSet = true
				}
			}
		}
	}
	cmd := state.syncInputFocus()

	m.launchOpts = state
	m.viewingLaunchOpts = true
	return cmd
}

func (m model) updateLaunchOptions(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.launchOpts == nil {
		m.viewingLaunchOpts = false
		return m, nil
	}
	s := m.launchOpts

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.input.SetWidth(calculateSearchWidth(m.width))
		return m, nil

	case tea.KeyPressMsg:
		isTextField := s.focusIdx == launchFieldWarp || s.focusIdx == s.extraFieldIdx()
		switch msg.String() {
		case "ctrl+c":
			if m.fetchCancel != nil {
				m.fetchCancel()
			}
			m.quitting = true
			return m, tea.Quit

		case "esc":
			m.viewingLaunchOpts = false
			m.launchOpts = nil
			return m, m.input.Focus()

		case "f1", "alt+?":
			m.openHelp(helpModeLaunchOptions)
			return m, nil

		case "?":
			if !isTextField {
				m.openHelp(helpModeLaunchOptions)
				return m, nil
			}

		case "enter":
			launched := s.buildLaunchPreset()
			if !m.isPresetReady(launched) {
				m.viewingLaunchOpts = false
				m.launchOpts = nil
				m.statusMsg = fmt.Sprintf("✗ Missing required files for %s (press Ctrl+F to fetch)", launched.Name)
				return m, m.input.Focus()
			}
			if m.fetchCancel != nil {
				m.fetchCancel()
			}
			m.selected = &launched
			m.viewingLaunchOpts = false
			m.quitting = true
			return m, tea.Quit

		case "ctrl+s":
			m.saveLaunchOptionsOverride()
			return m, nil

		case "ctrl+r":
			m.resetLaunchOptionsOverride()
			return m, nil

		case "up", "ctrl+p", "shift+tab":
			s.moveFocus(-1)
			return m, s.syncInputFocus()

		case "down", "ctrl+n", "tab":
			s.moveFocus(1)
			return m, s.syncInputFocus()

		case "ctrl+k":
			if !isTextField {
				s.moveFocus(-1)
				return m, s.syncInputFocus()
			}

		case "ctrl+j":
			if !isTextField {
				s.moveFocus(1)
				return m, s.syncInputFocus()
			}

		case "left":
			if !isTextField {
				s.adjustField(-1)
				return m, nil
			}

		case "right":
			if !isTextField {
				s.adjustField(1)
				return m, nil
			}

		case "space", " ":
			if !isTextField {
				s.adjustField(1)
				return m, nil
			}
		}
	}

	var cmd tea.Cmd
	switch s.focusIdx {
	case launchFieldWarp:
		s.warpInput, cmd = s.warpInput.Update(msg)
	case s.extraFieldIdx():
		s.extraInput, cmd = s.extraInput.Update(msg)
	}
	return m, cmd
}

func (s *launchOptionsState) adjustField(delta int) {
	switch s.focusIdx {
	case launchFieldEngine:
		if len(s.engines) > 0 {
			s.engineIdx = (s.engineIdx + delta + len(s.engines)) % len(s.engines)
		}
	case launchFieldSkill:
		s.skillIdx = (s.skillIdx + delta + len(skillOptions)) % len(skillOptions)
	case launchFieldPistolStart:
		s.pistolStart = !s.pistolStart
	case launchFieldFast:
		s.fast = !s.fast
	case launchFieldNoMonsters:
		s.noMonsters = !s.noMonsters
	case launchFieldRespawn:
		s.respawn = !s.respawn
	case launchFieldSoloNet:
		if s.isBoomEngine() {
			s.soloNet = !s.soloNet
		}
	case launchFieldComplevel:
		if s.isBoomEngine() {
			opts := s.effectiveComplevelOptions()
			s.complevelIdx = (s.complevelIdx + delta + len(opts)) % len(opts)
		}
	default:
		optIdx := s.focusIdx - launchFieldOptBase
		if optIdx >= 0 && optIdx < len(s.optionalFiles) {
			s.optionalFiles[optIdx].enabled = !s.optionalFiles[optIdx].enabled
		}
	}
}

func (m *model) saveLaunchOptionsOverride() {
	if m.launchOpts == nil {
		return
	}
	s := m.launchOpts
	catDir := m.catalogDir()
	engID := s.selectedEngine().ID
	appendArgs, argsErr := s.synthesizeAppendArgsE()
	if argsErr != nil {
		s.statusMsg = fmt.Sprintf("✗ Invalid extra args: %v", argsErr)
		return
	}
	appendEngArgs := s.synthesizeAppendEngineArgs()
	includeFiles := s.includedFileNames()
	excludeFiles := s.excludedFileNames()

	req := catalog.OverridePatchRequest{
		IncludeFiles: &includeFiles,
		ExcludeFiles: &excludeFiles,
	}
	if len(appendEngArgs) > 0 {
		req.AppendEngineArgs = &appendEngArgs
	}
	if s.soloNetFromSet && !s.soloNet &&
		s.existingOv != nil && s.existingOv.Set != nil && s.existingOv.Set.EngineArgs != nil {
		cleaned := make(map[string][]string, len(*s.existingOv.Set.EngineArgs))
		for k, slice := range *s.existingOv.Set.EngineArgs {
			if strings.EqualFold(k, engID) {
				filtered := filterOutFlag(slice, "-solonet")
				if filtered == nil {
					filtered = []string{}
				}
				cleaned[k] = filtered
			} else {
				cp := make([]string, len(slice))
				copy(cp, slice)
				cleaned[k] = cp
			}
		}
		req.SetEngineArgs = &cleaned
	}
	if s.isBoomEngine() {
		clOverride, clearCL := s.selectedComplevelOverride()
		if clearCL {
			if s.existingOv != nil && s.existingOv.Set != nil && s.existingOv.Set.Complevel != nil {
				req.ClearComplevel = true
			}
		} else {
			req.Complevel = clOverride
		}
	}
	if !strings.EqualFold(engID, s.base.Engine) {
		req.Engine = &engID
	} else if s.existingOv != nil && s.existingOv.Set != nil && s.existingOv.Set.Engine != nil {
		emptyEng := ""
		req.Engine = &emptyEng
	}
	if s.existingOv != nil && s.existingOv.Set != nil && s.existingOv.Set.Args != nil {
		req.SetArgs = &appendArgs
	} else {
		req.AppendArgs = &appendArgs
	}

	if catDir != "" {
		if _, _, err := catalog.ConfigPreset(catDir, m.catalog, s.presetID, req); err != nil {
			s.statusMsg = fmt.Sprintf("✗ Save failed: %v", err)
			return
		}
		if _, ov, err := catalog.LoadPresetBaseAndOverride(catDir, s.presetID); err == nil {
			s.existingOv = ov
		}
	}
	m.reloadCatalogAndIndex()
	s.statusMsg = fmt.Sprintf("✓ Saved override for %s", s.presetName)
	m.statusMsg = s.statusMsg
}

func (m *model) resetLaunchOptionsOverride() {
	if m.launchOpts == nil {
		return
	}
	s := m.launchOpts
	catDir := m.catalogDir()
	if catDir != "" {
		if _, _, err := catalog.ResetPresetOverride(catDir, m.catalog, s.presetID); err != nil {
			s.statusMsg = fmt.Sprintf("✗ Reset failed: %v", err)
			return
		}
	}
	s.existingOv = nil
	for i, e := range s.engines {
		if strings.EqualFold(e.ID, s.base.Engine) {
			s.engineIdx = i
			break
		}
	}
	s.parseArgsIntoFields(nil)
	for i := range s.optionalFiles {
		s.optionalFiles[i].enabled = !s.optionalFiles[i].spec.Disabled
	}
	m.reloadCatalogAndIndex()
	s.statusMsg = fmt.Sprintf("✓ Reset %s to curated defaults", s.presetName)
	m.statusMsg = s.statusMsg
}

func formatCheckbox(checked bool) string {
	if checked {
		return "[X]"
	}
	return "[ ]"
}

func (m model) renderLaunchOptionsView() string {
	boxWidth, _, interiorHeight := calculateReadmeDimensions(m.width, m.height)
	contentWidth := boxWidth - 2
	s := m.launchOpts

	leftPart := m.styles.RenderBrandPill(m.nerdFonts) +
		m.styles.FilterPrompt.Render("  Launch Options: "+s.presetName)
	rightLabel := " Default "
	if s.existingOv != nil {
		rightLabel = " Override Active "
	}
	rightPart := m.styles.StatsBody.Render(rightLabel)
	if m.nerdFonts {
		rightPart = renderCapsule(m.styles.StatsCap, m.styles.StatsBody, rightLabel)
	}
	header := renderHeaderBar(leftPart, rightPart, m.width)

	dimStyle := m.styles.Help.Faint(true)
	dimFocusStyle := m.styles.CursorText.Faint(true)
	isBoom := s.isBoomEngine()

	type formRow struct {
		label string
		value string
		dim   bool
	}
	rows := []formRow{
		{
			label: "Engine:",
			value: fmt.Sprintf("< %s >", s.selectedEngine().EffectiveDisplayName()),
		},
		{
			label: "Skill (-skill):",
			value: fmt.Sprintf("< %s >", skillOptions[s.skillIdx].label),
		},
		{
			label: "Warp (-warp):",
			value: s.warpInput.View(),
		},
		{
			label: "Pistol Start (-pistolstart):",
			value: formatCheckbox(s.pistolStart),
		},
		{
			label: "Fast Monsters (-fast):",
			value: formatCheckbox(s.fast),
		},
		{
			label: "No Monsters (-nomonsters):",
			value: formatCheckbox(s.noMonsters),
		},
		{
			label: "Respawn (-respawn):",
			value: formatCheckbox(s.respawn),
		},
		{
			label: "Solo-Net (-solonet):",
			value: formatCheckbox(s.soloNet),
			dim:   !isBoom,
		},
		{
			label: "Complevel (-complevel):",
			value: fmt.Sprintf("< %s >", s.complevelDisplayLabel()),
			dim:   !isBoom,
		},
	}
	for _, opt := range s.optionalFiles {
		rows = append(rows, formRow{
			label: "Optional File:",
			value: fmt.Sprintf("%s %s (Optional)", formatCheckbox(opt.enabled), opt.spec.Name),
		})
	}
	rows = append(rows, formRow{
		label: "Extra Args:",
		value: s.extraInput.View(),
	})

	var renderedRows []string
	for idx, r := range rows {
		paddedLabel := padOrTruncateName(r.label, 28)
		prefix := "  "
		labelStr := m.styles.Label.Render(paddedLabel)
		valStr := r.value
		if idx == s.focusIdx {
			prefix = m.styles.CursorBar.Render("▎ ")
			labelStr = m.styles.CursorText.Render(paddedLabel)
			if idx != launchFieldWarp && idx != s.extraFieldIdx() {
				valStr = m.styles.ValueBold.Render(r.value)
			}
		}
		if r.dim {
			if idx == s.focusIdx {
				labelStr = dimFocusStyle.Render(paddedLabel)
			} else {
				labelStr = dimStyle.Render(paddedLabel)
			}
			valStr = dimStyle.Render(r.value + " (Boom)")
		}
		renderedRows = append(renderedRows, prefix+labelStr+" "+valStr)
	}

	formBudget := interiorHeight - 2
	if formBudget < 1 {
		formBudget = 1
	}
	startIdx := 0
	if s.focusIdx >= formBudget {
		startIdx = s.focusIdx - formBudget + 1
	}
	endIdx := startIdx + formBudget
	if endIdx > len(renderedRows) {
		endIdx = len(renderedRows)
		startIdx = endIdx - formBudget
		if startIdx < 0 {
			startIdx = 0
		}
	}

	lines := make([]string, 0, interiorHeight)
	lines = append(lines, renderedRows[startIdx:endIdx]...)
	for len(lines) < formBudget {
		lines = append(lines, "")
	}

	previewHeader := m.styles.Label.Render("Command Preview:")
	if s.statusMsg != "" {
		statusStyled := m.styles.StatusReady.Render(s.statusMsg)
		if strings.HasPrefix(s.statusMsg, "✗") {
			statusStyled = m.styles.StatusMissing.Render(s.statusMsg)
		}
		previewHeader += "  " + statusStyled
	}
	previewCmd := engine.FormatLaunchPreview(s.buildLaunchPreset(), m.catalog, m.dirIndex, m.extraArgs)
	lines = append(lines, previewHeader, "  "+previewCmd)

	boxContent := formatBoxContent(lines, contentWidth, interiorHeight)
	boxTitle := fmt.Sprintf("Launch Options — %s", s.presetName)
	box := renderBoxWithTitle(boxContent, boxWidth, boxTitle, true, m.styles)
	footer := m.renderLaunchOptionsFooter()
	return "\n" + header + box + footer + "\n"
}

func (m model) renderLaunchOptionsFooter() string {
	items := []keyHelp{
		{"↑/↓/Tab", "Field"},
		{"←/→/Space", "Adjust"},
		{"Enter", "Launch"},
		{"Ctrl+S", "Save"},
		{"Ctrl+R", "Reset"},
		{"F1", "Help"},
		{"Esc", "Back"},
	}
	footer := m.styles.FormatKeyHelp(items)
	if m.width > 0 {
		return "\n\n" + truncateANSI(strings.TrimPrefix(footer, "\n\n"), m.width)
	}
	return footer
}
