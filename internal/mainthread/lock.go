// Package mainthread pins the process primary OS thread before any other
// audiobridge package init. Win32 (gogpu, systray) must create HWNDs and
// pump messages on that thread; if the main goroutine migrates first,
// a -H windowsgui process started from Explorer exits immediately.
package mainthread

import "runtime"

func init() {
	runtime.LockOSThread()
}
