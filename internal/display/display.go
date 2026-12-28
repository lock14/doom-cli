// Package display provides native display resolution and refresh rate
// detection.
package display

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const probeTimeout = 1500 * time.Millisecond

var (
	reResFormat       = regexp.MustCompile(`^\d+x\d+$`)
	reDarwinRes       = regexp.MustCompile(`(?i)Resolution:\s*(\d+)\s*x\s*(\d+)`)
	reDarwinRateRange = regexp.MustCompile(
		`(?i)(?:refresh rate|@)\s*:?\s*\d+(?:\.\d+)?\s*(?:hz)?\s*-\s*(\d+(?:\.\d+)?)`,
	)
	reDarwinRateSingle = regexp.MustCompile(
		`(?i)(?:refresh rate\s*:?\s*(\d+(?:\.\d+)?)|@\s*(\d+(?:\.\d+)?)\s*hz|(\d+(?:\.\d+)?)\s*hertz)`,
	)
	reXrandrRes     = regexp.MustCompile(`^\s*(\d+x\d+)\s+.*\*\+?`)
	reXrandrRate    = regexp.MustCompile(`(\d+(?:\.\d+)?)\*`)
	reWlrRes        = regexp.MustCompile(`(\d+x\d+)\s+px,\s+\d+(?:\.\d+)?\s+Hz\s+\([^)]*\bcurrent\b[^)]*\)`)
	reWlrRate       = regexp.MustCompile(`(\d+(?:\.\d+)?)\s+Hz\s+\([^)]*\bcurrent\b[^)]*\)`)
	reKscreenActive = regexp.MustCompile(`@(\d+(?:\.\d+)?)\*`)
	reKscreenAny    = regexp.MustCompile(`@(\d+(?:\.\d+)?)`)
	reWinController = regexp.MustCompile(`^(\d+)x(\d+)@(\d+)$`)
	reANSI          = regexp.MustCompile(`\x1b\[[0-9;]*m`)
)

func roundHz(raw string) int {
	if f, err := strconv.ParseFloat(raw, 64); err == nil && f > 0 {
		return int(f + 0.5)
	}
	return 0
}

func runProbe(ctx context.Context, name string, args ...string) ([]byte, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.WaitDelay = 500 * time.Millisecond
	return cmd.Output()
}

// DetectDisplay discovers both the primary monitor's resolution (such as
// "1920x1080") and refresh rate in Hz (such as 60, 144, or 240) in a single
// query pass where possible.
func DetectDisplay() (string, int) {
	return DetectDisplayContext(context.Background())
}

// DetectDisplayContext discovers both the primary monitor's resolution and
// refresh rate in Hz using a shared probe timeout bounded by ctx.
func DetectDisplayContext(ctx context.Context) (string, int) {
	if ctx == nil {
		ctx = context.Background()
	}
	probeCtx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	res, rate := detectDisplayOS(probeCtx, runtime.GOOS)
	if !reResFormat.MatchString(res) {
		res = "1920x1080"
	}
	if rate <= 0 {
		rate = 60
	}
	return res, rate
}

// DetectResolution attempts to discover the primary monitor's resolution (such
// as "1920x1080").
func DetectResolution() string {
	res, _ := DetectDisplay()
	return res
}

// DetectRefreshRate attempts to discover the primary monitor's refresh rate in
// Hz (such as 60, 144, or 240).
func DetectRefreshRate() int {
	_, rate := DetectDisplay()
	return rate
}

func parseDarwinBlock(block string) (string, int) {
	var res string
	var rate int
	if m := reDarwinRes.FindStringSubmatch(block); len(m) >= 3 {
		res = m[1] + "x" + m[2]
	}
	if m := reDarwinRateRange.FindStringSubmatch(block); len(m) >= 2 {
		if val := roundHz(m[1]); val > 0 {
			rate = val
		}
	}
	if rate == 0 {
		if m := reDarwinRateSingle.FindStringSubmatch(block); len(m) >= 4 {
			for _, grp := range m[1:4] {
				if grp == "" {
					continue
				}
				if val := roundHz(grp); val > 0 {
					rate = val
					break
				}
			}
		}
	}
	return res, rate
}

func parseDarwinDisplay(out string) (string, int) {
	// Prefer the display block marked "Main Display: Yes" on multi-monitor
	// Macs.
	if strings.Contains(out, "Main Display: Yes") {
		var blocks []string
		var cur strings.Builder
		for _, line := range strings.Split(out, "\n") {
			if strings.HasPrefix(line, "        ") && !strings.HasPrefix(line, "          ") &&
				strings.HasSuffix(strings.TrimSpace(line), ":") && cur.Len() > 0 {
				blocks = append(blocks, cur.String())
				cur.Reset()
			}
			cur.WriteString(line)
			cur.WriteByte('\n')
		}
		if cur.Len() > 0 {
			blocks = append(blocks, cur.String())
		}
		for _, blk := range blocks {
			if strings.Contains(blk, "Main Display: Yes") {
				if res, rate := parseDarwinBlock(blk); res != "" || rate > 0 {
					return res, rate
				}
			}
		}
	}
	return parseDarwinBlock(out)
}

func parseXrandrDisplay(out string) (string, int) {
	var primRes, fbRes string
	var primRate, fbRate int
	inPrimary := false

	scanner := bufio.NewScanner(strings.NewReader(out))
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) > 0 && line[0] != ' ' && line[0] != '\t' {
			if strings.Contains(line, " connected") {
				inPrimary = strings.Contains(line, " primary ") || strings.HasSuffix(line, " primary")
			} else {
				inPrimary = false
			}
			continue
		}

		var lineRes string
		var lineRate int
		if m := reXrandrRes.FindStringSubmatch(line); len(m) >= 2 {
			lineRes = m[1]
		}
		if m := reXrandrRate.FindStringSubmatch(line); len(m) >= 2 {
			if f, err := strconv.ParseFloat(m[1], 64); err == nil && f > 0 {
				lineRate = int(f + 0.5)
			}
		}
		if lineRes == "" && lineRate == 0 {
			continue
		}
		if inPrimary {
			if primRes == "" && lineRes != "" {
				primRes = lineRes
			}
			if primRate == 0 && lineRate > 0 {
				primRate = lineRate
			}
		} else {
			if fbRes == "" && lineRes != "" {
				fbRes = lineRes
			}
			if fbRate == 0 && lineRate > 0 {
				fbRate = lineRate
			}
		}
	}

	if primRes != "" && primRate > 0 {
		return primRes, primRate
	}
	if primRes != "" {
		return primRes, fbRate
	}
	return fbRes, fbRate
}

func parseWlrDisplay(out string) (string, int) {
	var res string
	var rate int
	if m := reWlrRes.FindStringSubmatch(out); len(m) >= 2 {
		res = m[1]
	}
	if m := reWlrRate.FindStringSubmatch(out); len(m) >= 2 {
		if f, err := strconv.ParseFloat(m[1], 64); err == nil && f > 0 {
			rate = int(f + 0.5)
		}
	}
	return res, rate
}

func parseKscreenRate(out string) int {
	clean := reANSI.ReplaceAllString(out, "")
	if m := reKscreenActive.FindStringSubmatch(clean); len(m) >= 2 {
		if val := roundHz(m[1]); val > 0 {
			return val
		}
	}
	if m := reKscreenAny.FindStringSubmatch(clean); len(m) >= 2 {
		if val := roundHz(m[1]); val > 0 {
			return val
		}
	}
	return 0
}

func parseWindowsDisplay(out string) (string, int) {
	type winMode struct {
		res    string
		pixels int
		rate   int
	}
	var modes []winMode
	var primaryRes string
	var fallbackRate int

	scanner := bufio.NewScanner(strings.NewReader(out))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if m := reWinController.FindStringSubmatch(line); len(m) >= 4 {
			w, wErr := strconv.Atoi(m[1])
			h, hErr := strconv.Atoi(m[2])
			r, rErr := strconv.Atoi(m[3])
			if wErr == nil && hErr == nil && w > 0 && h > 0 {
				rate := 0
				if rErr == nil && r > 0 {
					rate = r
				}
				modes = append(modes, winMode{
					res:    m[1] + "x" + m[2],
					pixels: w * h,
					rate:   rate,
				})
			} else if fallbackRate == 0 && rErr == nil && r > 0 {
				fallbackRate = r
			}
			continue
		}
		if primaryRes == "" && reResFormat.MatchString(line) {
			primaryRes = line
		} else if fallbackRate == 0 {
			if r, err := strconv.Atoi(line); err == nil && r > 0 {
				fallbackRate = r
			}
		}
	}

	if primaryRes != "" {
		bestRate := 0
		for _, md := range modes {
			if md.res == primaryRes && md.rate > bestRate {
				bestRate = md.rate
			}
		}
		if bestRate > 0 {
			return primaryRes, bestRate
		}
	}

	var best winMode
	for _, md := range modes {
		if best.res == "" || md.rate > best.rate || (md.rate == best.rate && md.pixels > best.pixels) {
			best = md
		}
	}
	// Prefer a physical hardware mode over an unmatched primaryRes, which holds
	// DPI-scaled logical bounds when Windows display scaling exceeds 100%.
	res := best.res
	if res == "" {
		res = primaryRes
	}
	rate := best.rate
	if rate <= 0 {
		rate = fallbackRate
	}
	return res, rate
}

func detectDisplayOS(ctx context.Context, goos string) (string, int) {
	switch goos {
	case "darwin":
		if out, err := runProbe(ctx, "system_profiler", "SPDisplaysDataType"); err == nil {
			return parseDarwinDisplay(string(out))
		}
		return "1920x1080", 60

	case "windows":
		res, rate := detectWindowsNativeDisplay()
		if res != "" && rate > 0 {
			return res, rate
		}
		winScript := "Get-CimInstance Win32_VideoController -ErrorAction SilentlyContinue | " +
			"ForEach-Object { \"$($_.CurrentHorizontalResolution)x$($_.CurrentVerticalResolution)" +
			"@$($_.CurrentRefreshRate)\" }; " +
			"Add-Type -AssemblyName System.Windows.Forms; " +
			"[System.Windows.Forms.Screen]::PrimaryScreen.Bounds.Width.ToString() + 'x' + " +
			"[System.Windows.Forms.Screen]::PrimaryScreen.Bounds.Height.ToString()"
		if out, err := runProbe(ctx, "powershell", "-NoProfile", "-NonInteractive", "-Command", winScript); err == nil {
			fbRes, fbRate := parseWindowsDisplay(string(out))
			if res == "" {
				res = fbRes
			}
			if rate <= 0 {
				rate = fbRate
			}
		}
		if res == "" {
			res = "1920x1080"
		}
		if rate <= 0 {
			rate = 60
		}
		return res, rate

	default: // linux and unix
		var res string
		var rate int
		if os.Getenv("WAYLAND_DISPLAY") != "" {
			if out, err := runProbe(ctx, "wlr-randr"); err == nil {
				res, rate = parseWlrDisplay(string(out))
			}
			if rate <= 0 {
				rate = detectKscreenRate(ctx)
			}
			if res == "" || rate <= 0 {
				if out, err := runProbe(ctx, "xrandr"); err == nil {
					xRes, xRate := parseXrandrDisplay(string(out))
					if res == "" {
						res = xRes
					}
					if rate <= 0 {
						rate = xRate
					}
				}
			}
		} else {
			if out, err := runProbe(ctx, "xrandr"); err == nil {
				res, rate = parseXrandrDisplay(string(out))
			}
			if res == "" || rate <= 0 {
				if out, err := runProbe(ctx, "wlr-randr"); err == nil {
					wRes, wRate := parseWlrDisplay(string(out))
					if res == "" {
						res = wRes
					}
					if rate <= 0 {
						rate = wRate
					}
				}
			}
			if rate <= 0 {
				rate = detectKscreenRate(ctx)
			}
		}
		if res == "" {
			res = detectDRMResolution()
		}
		return res, rate
	}
}

func detectDRMResolution() string {
	modes, _ := filepath.Glob("/sys/class/drm/*/modes")
	for _, modeFile := range modes {
		statusFile := filepath.Join(filepath.Dir(modeFile), "status")
		if statusData, err := os.ReadFile(statusFile); err == nil {
			if strings.TrimSpace(string(statusData)) != "connected" {
				continue
			}
		}
		if data, err := os.ReadFile(modeFile); err == nil {
			lines := strings.Split(string(data), "\n")
			if len(lines) > 0 {
				candidate := strings.TrimSpace(lines[0])
				if reResFormat.MatchString(candidate) {
					return candidate
				}
			}
		}
	}
	return ""
}

func detectKscreenRate(ctx context.Context) int {
	if out, err := runProbe(ctx, "kscreen-doctor", "-o"); err == nil {
		return parseKscreenRate(string(out))
	}
	return 0
}
