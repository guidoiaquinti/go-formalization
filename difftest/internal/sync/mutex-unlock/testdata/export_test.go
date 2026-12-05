package sync

func GoLeanMutexUnlock(state uint32) (uint32, uint32) {
	m := Mutex{state: int32(state)}
	m.Unlock()
	return uint32(m.state), m.sema
}

func GoLeanMutexUnlockSlow(state uint32) (uint32, uint32) {
	m := Mutex{state: int32(state)}
	m.unlockSlow(int32(state))
	return uint32(m.state), m.sema
}
