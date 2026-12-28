package display

import (
	"regexp"
	"testing"
	"unsafe"
)

func TestDevModeWLayout(t *testing.T) {
	t.Parallel()
	var dm devModeW
	if got := unsafe.Sizeof(dm); got != devModeWSize {
		t.Errorf("sizeof(devModeW) = %d, want %d", got, devModeWSize)
	}
	checks := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"dmSize", unsafe.Offsetof(dm.dmSize), 68},
		{"dmFields", unsafe.Offsetof(dm.dmFields), 72},
		{"dmPelsWidth", unsafe.Offsetof(dm.dmPelsWidth), 172},
		{"dmPelsHeight", unsafe.Offsetof(dm.dmPelsHeight), 176},
		{"dmDisplayFrequency", unsafe.Offsetof(dm.dmDisplayFrequency), 184},
	}
	for _, tc := range checks {
		if tc.got != tc.want {
			t.Errorf("offsetof(%s) = %d, want %d", tc.name, tc.got, tc.want)
		}
	}
}

func TestDetectWindowsNativeDisplay(t *testing.T) {
	t.Parallel()
	res, rate := detectWindowsNativeDisplay()
	if res == "" && rate == 0 {
		t.Skip("EnumDisplaySettingsW unavailable in headless session")
	}
	if matched, err := regexp.MatchString(`^\d+x\d+$`, res); err != nil || !matched {
		t.Errorf("detectWindowsNativeDisplay() resolution = %q, want WxH", res)
	}
	if rate <= 1 || rate > 1000 {
		t.Errorf("detectWindowsNativeDisplay() rate = %d, want 2..1000 Hz", rate)
	}
	t.Logf("EnumDisplaySettingsW detected %s @ %dHz", res, rate)
}
