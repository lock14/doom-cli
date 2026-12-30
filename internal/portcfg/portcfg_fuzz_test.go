package portcfg

import (
	"strings"
	"testing"
)

func FuzzPortCfgOverlaysAndDiff(f *testing.F) {
	f.Add(
		"input_turnleft 108 -1 -1\nscreen_resolution \"2560x1440\"\nsnd_soundfont \"/x.sf2\"\n",
		"bind \"l\" \"+left\"\nvid_maxfps 144\nfluid_patchset \"/x.sf2\"\n",
		"D:\\Games\\Doom\\\"bad\r\n\x00.sf2",
	)
	f.Add("", "", "")
	f.Add("sfx_volume 4\nsfx_volume 8\ncustom_key 1\n", "\n\n// comment\n\n", "/a/b/c.sf2")

	f.Fuzz(func(t *testing.T, dsdaOverlay, autoOverlay, sfPath string) {
		if len(dsdaOverlay) > 8192 || len(autoOverlay) > 8192 || len(sfPath) > 8192 {
			return
		}

		cleanRaw := sanitizeCfgValue(sfPath, false)
		if strings.ContainsAny(cleanRaw, "\"\r\n\x00") {
			t.Fatalf("sanitizeCfgValue(false) retained forbidden char in %q", cleanRaw)
		}
		cleanSlash := sanitizeCfgValue(sfPath, true)
		if strings.ContainsAny(cleanSlash, "\"\r\n\x00\\") {
			t.Fatalf("sanitizeCfgValue(true) retained forbidden char in %q", cleanSlash)
		}

		for _, line := range filterAutoexecOverlayLines(autoOverlay) {
			fields := strings.Fields(strings.TrimSpace(line))
			if len(fields) == 0 {
				continue
			}
			first := strings.ToLower(fields[0])
			if first == "fluid_patchset" || first == "vid_maxfps" {
				t.Fatalf("filterAutoexecOverlayLines leaked machine line %q", line)
			}
		}

		order, vals := parseDSDAOverlayMap(dsdaOverlay)
		for k := range vals {
			lk := strings.ToLower(strings.TrimSpace(k))
			if lk == "screen_resolution" || lk == "snd_soundfont" {
				t.Fatalf("parseDSDAOverlayMap leaked machine key %q", k)
			}
		}
		if len(order) != len(vals) {
			t.Fatalf("parseDSDAOverlayMap len(order)=%d != len(vals)=%d", len(order), len(vals))
		}

		base := renderBaseDSDADoom(nil, "1920x1080")
		rendered1 := applyDSDAOverlay(base, dsdaOverlay)
		diffLines := extractDSDAUserDiff(base, rendered1)
		rendered2 := applyDSDAOverlay(base, strings.Join(diffLines, "\n"))
		if !ConfigsInSync(rendered1, rendered2) {
			t.Fatalf("DSDA overlay round-trip not idempotent for overlay %q", dsdaOverlay)
		}

		_ = computeLineDiff(
			strings.Split(normalizeLineEndings(dsdaOverlay), "\n"),
			strings.Split(normalizeLineEndings(autoOverlay), "\n"),
		)
	})
}
