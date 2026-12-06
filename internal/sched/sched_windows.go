//go:build windows

package sched

import (
	"syscall"
	"unsafe"
)

const (
	abovenormalPriorityClass = 0x00008000
	threadPriorityHighest    = 2
)

var (
	kernel32                  = syscall.NewLazyDLL("kernel32.dll")
	avrt                      = syscall.NewLazyDLL("avrt.dll")
	procSetPriorityClass      = kernel32.NewProc("SetPriorityClass")
	procGetCurrentProcess     = kernel32.NewProc("GetCurrentProcess")
	procGetCurrentThread      = kernel32.NewProc("GetCurrentThread")
	procSetThreadPriority     = kernel32.NewProc("SetThreadPriority")
	procAvSetMmThreadChars    = avrt.NewProc("AvSetMmThreadCharacteristicsW")
	procAvRevertMmThreadChars = avrt.NewProc("AvRevertMmThreadCharacteristics")
)

func boost() func() {
	proc, _, _ := procGetCurrentProcess.Call()
	procSetPriorityClass.Call(proc, abovenormalPriorityClass)

	thr, _, _ := procGetCurrentThread.Call()
	procSetThreadPriority.Call(thr, threadPriorityHighest)

	// MMCSS "Pro Audio" gives the thread guaranteed scheduling slices even
	// when other processes saturate the CPU.
	var handle uintptr
	if procAvSetMmThreadChars.Find() == nil {
		name, _ := syscall.UTF16PtrFromString("Pro Audio")
		var taskIndex uint32
		handle, _, _ = procAvSetMmThreadChars.Call(uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(&taskIndex)))
	}
	return func() {
		if handle != 0 {
			procAvRevertMmThreadChars.Call(handle)
		}
		procSetThreadPriority.Call(thr, 0)
	}
}
