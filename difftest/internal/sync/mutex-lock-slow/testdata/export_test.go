package sync

import "sync/atomic"

func GoLeanNewMutexLockSlow(state int32) *Mutex {
	return &Mutex{state: state}
}

func GoLeanMutexLockSlow(m *Mutex) {
	m.lockSlow()
}

func GoLeanMutexLockSlowState(m *Mutex) int32 {
	return atomic.LoadInt32(&m.state)
}

func GoLeanMutexLockSlowHandoff(m *Mutex) {
	runtime_Semrelease(&m.sema, true, 0)
}
