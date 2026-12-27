package tui

import (
	"regexp"

	tea "charm.land/bubbletea/v2"
)

var reANSIStrip = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]|\x1b\][^\x07]*\x07`)

func keyCode(code rune) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: code}
}

func keyCtrl(r rune) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: r, Mod: tea.ModCtrl}
}

func keyRune(r rune) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: r, Text: string(r)}
}

func sendText(m model, s string) model {
	for _, r := range s {
		newM, _ := m.Update(keyRune(r))
		m = newM.(model)
	}
	return m
}

func stripANSI(s string) string {
	return reANSIStrip.ReplaceAllString(s, "")
}

func viewString(m model) string {
	return m.View().Content
}
