package sync

func GoLeanMutexLockStable(state int32) int32 {
	m := Mutex{state: state}
	m.Lock()
	return m.state
}
