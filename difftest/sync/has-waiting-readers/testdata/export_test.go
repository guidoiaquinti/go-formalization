package sync

func GoLeanHasWaitingReaders(count int32) bool {
	var rw RWMutex
	rw.readerCount.Store(count)
	return syscall_hasWaitingReaders(&rw)
}
