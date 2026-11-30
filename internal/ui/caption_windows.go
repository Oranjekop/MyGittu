package ui

import (
	"unsafe"

	native "github.com/egoist/mygo/ui"
	"golang.org/x/sys/windows"
)

var setWindowAttribute = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")

func StyleCaption(handle uintptr, background, foreground native.Color) {
	const captionColor, captionText, cornerPreference = 35, 36, 33
	const round = 2
	corners := uint32(round)
	setWindowAttribute.Call(handle, cornerPreference, uintptr(unsafe.Pointer(&corners)), unsafe.Sizeof(corners))
	for _, item := range []struct {
		attribute uintptr
		color     native.Color
	}{{captionColor, background}, {captionText, foreground}} {
		rgb := uint32(item.color.R) | uint32(item.color.G)<<8 | uint32(item.color.B)<<16
		// Older Windows builds keep the system caption colors.
		setWindowAttribute.Call(handle, item.attribute, uintptr(unsafe.Pointer(&rgb)), unsafe.Sizeof(rgb))
	}
}
