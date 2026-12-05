package sync

func GoLeanRWMutexLock(active, early int32) (int32, int32, bool, bool) {
	// A negative readerWait represents releases between the count
	// snapshot and the readerWait update. Preload the writer permit
	// to observe acquisition without parking.
	rw := RWMutex{writerSem: 1}
	rw.readerCount.Store(active)
	rw.readerWait.Store(-early)
	rw.Lock()
	acquired := rw.w.TryLock()
	rw.w.Unlock()
	return rw.readerCount.Load(), rw.readerWait.Load(), rw.writerSem == 0, !acquired
}
