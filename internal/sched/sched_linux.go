//go:build linux

package sched

import (
	"sync"
	"syscall"
	"unsafe"

	"github.com/godbus/dbus/v5"
)

const (
	schedOther = 0
	schedRR    = 2
	rtPrio     = 10
	rlimitRTTm = 15 // RLIMIT_RTTIME, microseconds of CPU without blocking
)

type schedParam struct{ priority int32 }

func setScheduler(tid, policy, prio int) error {
	p := schedParam{int32(prio)}
	_, _, e := syscall.Syscall(syscall.SYS_SCHED_SETSCHEDULER, uintptr(tid), uintptr(policy), uintptr(unsafe.Pointer(&p)))
	if e != 0 {
		return e
	}
	return nil
}

var rtOnce sync.Once

// limitRT caps how long a real-time thread may run without blocking, so a
// bug can never lock up the machine. rtkit also requires it to be set.
func limitRT() {
	rtOnce.Do(func() {
		lim := syscall.Rlimit{Cur: 200000, Max: 200000}
		syscall.Syscall(syscall.SYS_SETRLIMIT, rlimitRTTm, uintptr(unsafe.Pointer(&lim)), 0)
	})
}

// rtkit asks the RealtimeKit daemon (shipped with PipeWire/PulseAudio
// systems) to make the thread real-time without needing privileges.
func rtkit(tid int) bool {
	conn, err := dbus.SystemBus()
	if err != nil {
		return false
	}
	obj := conn.Object("org.freedesktop.RealtimeKit1", "/org/freedesktop/RealtimeKit1")
	prio := uint32(rtPrio)
	if v, err := obj.GetProperty("org.freedesktop.RealtimeKit1.MaxRealtimePriority"); err == nil {
		if max, ok := v.Value().(int32); ok && max > 0 && uint32(max) < prio {
			prio = uint32(max)
		}
	}
	call := obj.Call("org.freedesktop.RealtimeKit1.MakeThreadRealtime", 0, uint64(tid), prio)
	return call.Err == nil
}

func boost() func() {
	tid := syscall.Gettid()
	limitRT()

	// 1. Direct real-time, works with an rtprio limit (audio group).
	// 2. rtkit, works unprivileged on desktop systems.
	if setScheduler(tid, schedRR, rtPrio) == nil || rtkit(tid) {
		return func() { setScheduler(tid, schedOther, 0) }
	}

	// 3. Plain nice, only works with privileges.
	if err := syscall.Setpriority(syscall.PRIO_PROCESS, tid, -10); err != nil {
		return func() {}
	}
	return func() { syscall.Setpriority(syscall.PRIO_PROCESS, tid, 0) }
}
