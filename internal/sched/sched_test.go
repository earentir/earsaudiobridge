package sched

import "testing"

func TestBoostDoesNotPanic(t *testing.T) {
	undo := Boost()
	undo()
}
