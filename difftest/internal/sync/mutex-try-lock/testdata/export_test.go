package sync

func GoLeanTryLockState(state uint32, semaphore uint32) (bool, uint32, uint32) {
	m := Mutex{state: int32(state), sema: semaphore}
	acquired := m.TryLock()
	return acquired, uint32(m.state), m.sema
}
