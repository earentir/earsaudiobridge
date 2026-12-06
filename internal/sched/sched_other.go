//go:build !windows && !linux && !darwin

package sched

func boost() func() { return func() {} }
