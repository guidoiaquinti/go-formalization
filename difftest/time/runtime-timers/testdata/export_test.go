package time

import "unsafe"

func GoLeanRuntimeTimerSync(c chan Time) unsafe.Pointer { return syncTimer(c) }

func GoLeanRuntimeTimerNew(delay, period Duration, f func(any, uintptr, int64), arg any) *Timer {
	timer := newTimer(when(delay), int64(period), f, arg, nil)
	if timer == nil || !timer.initTimer {
		panic("runtime newTimer returned an uninitialized timer")
	}
	return timer
}

func GoLeanRuntimeTimerStop(timer *Timer) bool { return stopTimer(timer) }

func GoLeanRuntimeTimerReset(timer *Timer, delay, period Duration) bool {
	return resetTimer(timer, when(delay), int64(period))
}
