//go:build darwin

package sched

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

const (
	qosClassUserInteractive = 0x21
	threadTimeConstraint    = 2 // THREAD_TIME_CONSTRAINT_POLICY
	timeConstraintCount     = 4 // policy struct size in 32-bit words

	// NSActivityUserInitiatedAllowingIdleSystemSleep | NSActivityLatencyCritical
	activityOptions = 0x00EFFFFF | 0xFF00000000
)

type timebaseInfo struct{ numer, denom uint32 }

// timeConstraintPolicy mirrors thread_time_constraint_policy_data_t.
type timeConstraintPolicy struct {
	period      uint32
	computation uint32
	constraint  uint32
	preemptible int32
}

var (
	initOnce sync.Once
	ready    bool

	setQoS         func(class uint32, relPrio int32) int32
	machThreadSelf func() uint32
	threadPolicy   func(thread uint32, flavor uint32, policy unsafe.Pointer, count uint32) int32
	timebase       func(info *timebaseInfo) int32

	numer, denom uint32 = 1, 1

	// Held for the life of the process so macOS never App-Naps us.
	activity objc.ID
)

func setup() {
	initOnce.Do(func() {
		lib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		purego.RegisterLibFunc(&setQoS, lib, "pthread_set_qos_class_self_np")
		purego.RegisterLibFunc(&machThreadSelf, lib, "mach_thread_self")
		purego.RegisterLibFunc(&threadPolicy, lib, "thread_policy_set")
		purego.RegisterLibFunc(&timebase, lib, "mach_timebase_info")

		var tb timebaseInfo
		if timebase(&tb) == 0 && tb.numer != 0 && tb.denom != 0 {
			numer, denom = tb.numer, tb.denom
		}
		ready = true

		disableAppNap()
	})
}

// disableAppNap tells macOS this process does latency-critical work, so it
// is not throttled when hidden or in the background.
func disableAppNap() {
	if _, err := purego.Dlopen("/System/Library/Frameworks/Foundation.framework/Foundation", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
		return
	}
	info := objc.ID(objc.GetClass("NSProcessInfo")).Send(objc.RegisterName("processInfo"))
	if info == 0 {
		return
	}
	reason := "Streaming real-time audio"
	b := append([]byte(reason), 0)
	str := objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("stringWithUTF8String:"), unsafe.Pointer(&b[0]))
	if str == 0 {
		return
	}
	token := info.Send(objc.RegisterName("beginActivityWithOptions:reason:"), uint64(activityOptions), str)
	if token != 0 {
		// Retain so the activity outlives the autoreleased token.
		token.Send(objc.RegisterName("retain"))
		activity = token
	}
}

// nsToMach converts nanoseconds to mach absolute time units.
func nsToMach(ns uint64) uint32 {
	return uint32(ns * uint64(denom) / uint64(numer))
}

func boost() func() {
	setup()
	if !ready {
		return func() {}
	}
	setQoS(qosClassUserInteractive, 0)

	// Real-time class, like CoreAudio's own I/O thread: a 20 ms audio frame
	// period, up to 2 ms of CPU needed per period, finished within 10 ms.
	p := timeConstraintPolicy{
		period:      nsToMach(20_000_000),
		computation: nsToMach(2_000_000),
		constraint:  nsToMach(10_000_000),
		preemptible: 1,
	}
	threadPolicy(machThreadSelf(), threadTimeConstraint, unsafe.Pointer(&p), timeConstraintCount)
	return func() {}
}
