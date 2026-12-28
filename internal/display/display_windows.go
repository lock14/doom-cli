package display

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	enumCurrentSettings = ^uint32(0)
	devModeWSize        = 220
)

var (
	user32DLL        = windows.NewLazySystemDLL("user32.dll")
	procEnumDisplayW = user32DLL.NewProc("EnumDisplaySettingsW")
)

// devModeW mirrors the Win32 DEVMODEW structure from wingdi.h. Field order and
// sizes must remain exact (220 bytes total) for EnumDisplaySettingsW.
type devModeW struct {
	dmDeviceName         [32]uint16
	dmSpecVersion        uint16
	dmDriverVersion      uint16
	dmSize               uint16
	dmDriverExtra        uint16
	dmFields             uint32
	dmPositionX          int32
	dmPositionY          int32
	dmDisplayOrientation uint32
	dmDisplayFixedOutput uint32
	dmColor              int16
	dmDuplex             int16
	dmYResolution        int16
	dmTTOption           int16
	dmCollate            int16
	dmFormName           [32]uint16
	dmLogPixels          uint16
	dmBitsPerPel         uint32
	dmPelsWidth          uint32
	dmPelsHeight         uint32
	dmDisplayFlags       uint32
	dmDisplayFrequency   uint32
	dmICMMethod          uint32
	dmICMIntent          uint32
	dmMediaType          uint32
	dmDitherType         uint32
	dmReserved1          uint32
	dmReserved2          uint32
	dmPanningWidth       uint32
	dmPanningHeight      uint32
}

// detectWindowsNativeDisplay queries the primary Windows display's active
// hardware mode via EnumDisplaySettingsW, returning true physical pixel
// dimensions and refresh rate unaffected by DPI scaling.
func detectWindowsNativeDisplay() (string, int) {
	var dm devModeW
	dm.dmSize = uint16(unsafe.Sizeof(dm))

	ret, _, _ := procEnumDisplayW.Call(
		0,
		uintptr(enumCurrentSettings),
		uintptr(unsafe.Pointer(&dm)),
	)
	if ret == 0 {
		return "", 0
	}

	var res string
	if dm.dmPelsWidth > 0 && dm.dmPelsHeight > 0 {
		res = fmt.Sprintf("%dx%d", dm.dmPelsWidth, dm.dmPelsHeight)
	}
	// Win32 documents dmDisplayFrequency 0 and 1 as hardware default sentinel
	// values rather than actual Hz.
	var rate int
	if dm.dmDisplayFrequency > 1 && dm.dmDisplayFrequency <= 1000 {
		rate = int(dm.dmDisplayFrequency)
	}
	return res, rate
}
