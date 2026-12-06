// Package sched raises the scheduling priority of audio-critical threads so
// heavy CPU load from other processes (a game loading, a build) does not
// starve them and cause dropouts.
package sched

import "runtime"

// Boost pins the calling goroutine to its OS thread and raises that thread's
// priority. The returned function restores the thread. Failures are ignored:
// an unboosted thread still works, it is just more exposed to CPU contention.
func Boost() func() {
	runtime.LockOSThread()
	undo := boost()
	return func() {
		undo()
		runtime.UnlockOSThread()
	}
}
