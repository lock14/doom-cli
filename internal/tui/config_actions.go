package tui

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"

	"github.com/lock14/doom-cli/internal/catalog"
	"github.com/lock14/doom-cli/internal/config"
	"github.com/lock14/doom-cli/internal/engine"
	"github.com/lock14/doom-cli/internal/portcfg"
)

func (m *model) adjustConfigField(delta int) {
	s := m.cfgMgr
	if s == nil {
		return
	}
	switch s.activeTab {
	case configTabCLI:
		switch s.focusIdx {
		case cliFieldTheme:
			if len(s.themes) > 0 {
				s.themeIdx = (s.themeIdx + delta + len(s.themes)) % len(s.themes)
				m.theme = s.themes[s.themeIdx]
				m.styles = CompileStyles(m.theme)
				setPlaceholderStyle(&m.input, m.styles.Placeholder)
				s.applyStyles(m.styles)
			}
		case cliFieldNerdFonts:
			m.nerdFonts = !m.nerdFonts
		}
	case configTabEngines:
		switch s.focusIdx {
		case engFieldSelect:
			if len(s.engines) > 0 {
				if s.isTab2Dirty() && !s.confirmDiscardEng {
					s.confirmDiscardEng = true
					s.statusMsg = "Unsaved engine edits: press ←/→ again to discard, or Ctrl+S to save"
					return
				}
				s.statusMsg = ""
				nextIdx := (s.engineIdx + delta + len(s.engines)) % len(s.engines)
				s.loadEngineFields(nextIdx, m.styles)
			}
		case engFieldArgsStyle:
			s.confirmDiscardEng = false
			if s.engArgsStyle == "boom" {
				s.engArgsStyle = "zdoom"
			} else {
				s.engArgsStyle = "boom"
			}
		}
	case configTabPorts:
		s.focusIdx = (s.focusIdx + delta + portFieldCount) % portFieldCount
	}
}

func (m *model) activatePortConfigAction() {
	s := m.cfgMgr
	if s == nil {
		return
	}
	m.ensurePathsAndConfig()
	switch s.focusIdx {
	case portFieldViewDiff:
		var buf bytes.Buffer
		if _, err := portcfg.DiffConfigsWithDisplay(m.paths, s.detectedRes, s.detectedRate, &buf); err != nil {
			s.statusMsg = fmt.Sprintf("✗ Diff failed: %v", err)
			return
		}
		_, vpWidth, vpHeight := calculateReadmeDimensions(m.width, m.height)
		s.diffViewport = viewport.New(viewport.WithWidth(vpWidth), viewport.WithHeight(vpHeight))
		s.diffViewport.SetContent(buf.String())
		s.viewingDiff = true
	case portFieldDeploy:
		var buf bytes.Buffer
		if err := portcfg.DeployConfigsWithDisplay(
			m.paths, s.detectedRes, s.detectedRate, true, &buf,
		); err != nil {
			s.statusMsg = fmt.Sprintf("✗ Deploy failed: %v", err)
			return
		}
		s.refreshPortConfigStatus(m.paths)
		s.statusMsg = "✓ Deployed autoexec.cfg and dsda-doom.cfg"
		m.statusMsg = s.statusMsg
	case portFieldSave:
		m.savePortConfigOverrides()
	}
}

func (m *model) savePortConfigOverrides() {
	s := m.cfgMgr
	if s == nil {
		return
	}
	m.ensurePathsAndConfig()
	var buf bytes.Buffer
	if err := portcfg.SaveUserConfigs(m.paths, "all", &buf); err != nil {
		s.statusMsg = fmt.Sprintf("✗ Save failed: %v", err)
		return
	}
	s.refreshPortConfigStatus(m.paths)
	uzLines, dsdaKeys := portcfg.UserOverlayCounts(m.paths)
	if uzLines == 0 && dsdaKeys == 0 {
		s.statusMsg = "✓ Live port configs match curated defaults"
	} else {
		s.statusMsg = fmt.Sprintf("✓ Saved personal overrides to %s", m.paths.PortCfgDir)
	}
	m.statusMsg = s.statusMsg
}

func (m *model) resetPortConfigOverrides() tea.Cmd {
	s := m.cfgMgr
	if s == nil {
		return nil
	}
	m.ensurePathsAndConfig()
	var buf bytes.Buffer
	removed, err := portcfg.ResetUserConfigs(m.paths, "all", &buf)
	if err != nil {
		s.statusMsg = fmt.Sprintf("✗ Reset failed: %v", err)
		return nil
	}
	s.refreshPortConfigStatus(m.paths)
	if removed {
		s.statusMsg = "✓ Reset personal port config overrides"
	} else {
		s.statusMsg = "ℹ No personal port config overrides configured"
	}
	m.statusMsg = s.statusMsg
	return nil
}

func (m *model) saveActiveConfigTab() tea.Cmd {
	s := m.cfgMgr
	if s == nil {
		return nil
	}
	m.ensurePathsAndConfig()

	switch s.activeTab {
	case configTabCLI:
		stagedCfg := *m.appConfig
		stagedPaths := *m.paths
		newThemeSrc := s.themeSource
		newNerdSrc := s.nerdFontsSource
		newWadsSrc := s.wadsDirSource
		newExtraSrc := s.extraDirsSource
		newBinSrc := s.binDirSource
		newSFSrc := s.sfDirSource

		themeChanged := !strings.EqualFold(m.theme.Name, s.initialThemeName)
		if themeChanged || newThemeSrc == "config" {
			stagedCfg.Theme = m.theme.Name
			if themeChanged && newThemeSrc == "default" {
				newThemeSrc = "config"
			}
		}
		nerdChanged := m.nerdFonts != s.initialNerdFonts
		if nerdChanged || newNerdSrc == "config" {
			stagedCfg.SetNerdFonts(m.nerdFonts)
			if nerdChanged && newNerdSrc == "default" {
				newNerdSrc = "config"
			}
		}

		defPaths := config.GetPaths()
		wadsVal := strings.TrimSpace(s.wadsDirInput.Value())
		extraVal := strings.TrimSpace(s.extraDirsInput.Value())
		binVal := strings.TrimSpace(s.binDirInput.Value())
		sfVal := strings.TrimSpace(s.sfDirInput.Value())

		if wadsVal != strings.TrimSpace(s.initialWadsDir) {
			stagedCfg.WadsDir = wadsVal
			if wadsVal != "" {
				stagedPaths.WadsDir = wadsVal
				if newWadsSrc == "default" {
					newWadsSrc = "config"
				}
			} else {
				stagedPaths.WadsDir = defPaths.WadsDir
				wadsVal = defPaths.WadsDir
				if newWadsSrc == "config" {
					newWadsSrc = "default"
				}
			}
		}
		if extraVal != strings.TrimSpace(s.initialExtraDirs) {
			parsed := config.ParsePathList(extraVal)
			stagedCfg.WadsDirs = parsed
			stagedPaths.WadsDirs = parsed
			if len(parsed) > 0 && newExtraSrc == "default" {
				newExtraSrc = "config"
			} else if len(parsed) == 0 && newExtraSrc == "config" {
				newExtraSrc = "default"
			}
		}
		if binVal != strings.TrimSpace(s.initialBinDir) {
			stagedCfg.BinDir = binVal
			if binVal != "" {
				stagedPaths.SetBinDir(binVal)
				if newBinSrc == "default" {
					newBinSrc = "config"
				}
			} else {
				stagedPaths.SetBinDir(defPaths.BinDir)
				binVal = defPaths.BinDir
				if newBinSrc == "config" {
					newBinSrc = "default"
				}
			}
		}
		if sfVal != strings.TrimSpace(s.initialSFDir) {
			stagedCfg.SoundFontsDir = sfVal
			if sfVal != "" {
				stagedPaths.SetSoundFontsDir(sfVal)
				if newSFSrc == "default" {
					newSFSrc = "config"
				}
			} else {
				stagedPaths.SetSoundFontsDir(defPaths.SoundFontsDir)
				sfVal = defPaths.SoundFontsDir
				if newSFSrc == "config" {
					newSFSrc = "default"
				}
			}
		}

		if err := config.SaveConfig(&stagedPaths, &stagedCfg); err != nil {
			s.statusMsg = fmt.Sprintf("✗ Save failed: %v", err)
			return nil
		}

		*m.appConfig = stagedCfg
		*m.paths = stagedPaths
		s.wadsDirInput.SetValue(wadsVal)
		s.binDirInput.SetValue(binVal)
		s.sfDirInput.SetValue(sfVal)
		s.themeSource = newThemeSrc
		s.nerdFontsSource = newNerdSrc
		s.wadsDirSource = newWadsSrc
		s.extraDirsSource = newExtraSrc
		s.binDirSource = newBinSrc
		s.sfDirSource = newSFSrc

		s.savedTheme = m.theme
		s.savedNerdFonts = m.nerdFonts
		s.initialThemeName = m.theme.Name
		s.initialNerdFonts = m.nerdFonts
		s.initialWadsDir = wadsVal
		s.initialExtraDirs = extraVal
		s.initialBinDir = binVal
		s.initialSFDir = sfVal

		m.themeSource = s.themeSource
		m.nerdFontsSource = s.nerdFontsSource
		m.wadsDirSource = s.wadsDirSource
		m.wadsDirsSource = s.extraDirsSource
		m.binDirSource = s.binDirSource
		m.soundFontsSource = s.sfDirSource

		m.wadRoots = m.paths.WadRoots()
		if m.autoCatalog && !m.explicitAllSet && m.catalog != nil {
			probeIdx := catalog.NewDirIndex(m.wadRoots...).WithCatalog(m.catalog)
			if lib, _ := m.catalog.LibraryPresets(probeIdx); len(lib) > 0 {
				m.autoCatalog = false
				m.showAllPresets = false
			}
		}
		m.rebuildIndexAndTargets()
		s.refreshPortConfigStatus(m.paths)
		s.statusMsg = fmt.Sprintf("✓ Saved CLI settings to %s", filepath.Base(m.paths.ConfigFile))
		m.statusMsg = s.statusMsg
		return nil

	case configTabEngines:
		if len(s.engines) == 0 {
			return nil
		}
		eng := s.engines[s.engineIdx]
		bin := strings.TrimSpace(s.engBinaryInput.Value())
		style := strings.TrimSpace(s.engArgsStyle)
		defArgs, defErr := engine.SplitCommandArgs(s.engDefaultInput.Value())
		if defErr != nil {
			s.statusMsg = fmt.Sprintf("✗ Default args error: %v", defErr)
			return nil
		}
		prefArgs, prefErr := engine.SplitCommandArgs(s.engPrefixInput.Value())
		if prefErr != nil {
			s.statusMsg = fmt.Sprintf("✗ Prefix args error: %v", prefErr)
			return nil
		}
		badge := strings.TrimSpace(s.engBadgeInput.Value())
		dispName := strings.TrimSpace(s.engDisplayInput.Value())
		emptyAppend := []string{}

		var opts catalog.EngineOverrideOptions
		if bin != strings.TrimSpace(s.initialEngBinary) {
			opts.Binary = &bin
		}
		if style != strings.TrimSpace(s.initialEngStyle) {
			opts.ArgsStyle = &style
		}
		if engine.JoinCommandArgs(defArgs) != strings.TrimSpace(s.initialEngDefault) {
			opts.DefaultArgs = &defArgs
			opts.AppendArgs = &emptyAppend
		}
		if engine.JoinCommandArgs(prefArgs) != strings.TrimSpace(s.initialEngPrefix) {
			opts.PrefixArgs = &prefArgs
		}
		if badge != strings.TrimSpace(s.initialEngBadge) {
			opts.Badge = &badge
		}
		if dispName != strings.TrimSpace(s.initialEngDisplay) {
			opts.DisplayName = &dispName
		}

		changed := opts.Binary != nil ||
			opts.ArgsStyle != nil ||
			opts.DefaultArgs != nil ||
			opts.PrefixArgs != nil ||
			opts.Badge != nil ||
			opts.DisplayName != nil
		if !changed && !eng.Overridden {
			s.statusMsg = "ℹ No engine changes to save"
			return nil
		}
		catDir := m.catalogDir()
		if _, err := catalog.ConfigEngine(catDir, m.catalog, eng.ID, opts); err != nil {
			s.statusMsg = fmt.Sprintf("✗ Save failed: %v", err)
			return nil
		}
		m.reloadCatalogAndIndex()
		s.engines = m.availableEngines()
		s.loadEngineFields(s.engineIdx, m.styles)
		cmd := s.syncFocus()
		s.statusMsg = fmt.Sprintf("✓ Saved engine override for %s", eng.ID)
		m.statusMsg = s.statusMsg
		return cmd

	case configTabPorts:
		m.savePortConfigOverrides()
		return nil
	}
	return nil
}

func (m *model) resetEngineConfigOverride() tea.Cmd {
	s := m.cfgMgr
	if s == nil || len(s.engines) == 0 {
		return nil
	}
	eng := s.engines[s.engineIdx]
	catDir := m.catalogDir()
	if err := catalog.ResetEngineOverride(catDir, m.catalog, eng.ID); err != nil {
		s.statusMsg = fmt.Sprintf("✗ Reset failed: %v", err)
		return nil
	}
	m.reloadCatalogAndIndex()
	s.engines = m.availableEngines()
	s.loadEngineFields(s.engineIdx, m.styles)
	cmd := s.syncFocus()
	s.statusMsg = fmt.Sprintf("✓ Reset engine override for %s", eng.ID)
	m.statusMsg = s.statusMsg
	return cmd
}
