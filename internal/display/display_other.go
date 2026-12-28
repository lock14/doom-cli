//go:build !windows

package display

func detectWindowsNativeDisplay() (string, int) {
	return "", 0
}
