//go:build windows

package panel

import (
	"unsafe"

	"github.com/gogpu/gogpu"
	"github.com/gogpu/ui/widget"
	"golang.org/x/sys/windows"
)

var (
	modUser32                 = windows.NewLazySystemDLL("user32.dll")
	modDwmapi                 = windows.NewLazySystemDLL("dwmapi.dll")
	procGetActiveWindow       = modUser32.NewProc("GetActiveWindow")
	procDwmSetWindowAttribute = modDwmapi.NewProc("DwmSetWindowAttribute")
)

const (
	dwmwaUseImmersiveDarkModeBefore20H1 = 19
	dwmwaUseImmersiveDarkMode           = 20
	dwmwaCaptionColor                   = 35
	dwmwaTextColor                      = 36
)

func applySystemCaption(gpu *gogpu.App) {
	if gpu == nil || !osPrefersDark() {
		return
	}
	hwnd, _, _ := procGetActiveWindow.Call()
	if hwnd == 0 {
		return
	}
	var dark int32 = 1
	_, _, _ = procDwmSetWindowAttribute.Call(hwnd, dwmwaUseImmersiveDarkMode, uintptr(unsafe.Pointer(&dark)), 4)
	_, _, _ = procDwmSetWindowAttribute.Call(hwnd, dwmwaUseImmersiveDarkModeBefore20H1, uintptr(unsafe.Pointer(&dark)), 4)
	cs := look.cs()
	caption := colorrefBGR(cs.Surface)
	text := colorrefBGR(cs.OnSurface)
	_, _, _ = procDwmSetWindowAttribute.Call(hwnd, dwmwaCaptionColor, uintptr(unsafe.Pointer(&caption)), 4)
	_, _, _ = procDwmSetWindowAttribute.Call(hwnd, dwmwaTextColor, uintptr(unsafe.Pointer(&text)), 4)
}

func colorrefBGR(c widget.Color) int32 {
	r := int32(c.R*255 + 0.5)
	g := int32(c.G*255 + 0.5)
	b := int32(c.B*255 + 0.5)
	return r | g<<8 | b<<16
}
