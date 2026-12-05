package sync

func GoLeanRWMutexRLock(count int32) (int32, bool) {
	// Preload one permit so both branches can be observed without relying
	// on scheduling or starting a goroutine per synthetic state.
	rw := RWMutex{readerSem: 1}
	rw.readerCount.Store(count)
	rw.RLock()
	return rw.readerCount.Load(), rw.readerSem == 0
}
