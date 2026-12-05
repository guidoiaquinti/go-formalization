package sync

// Collect nested results without allocating or calling into the scheduler
// before every pin has been released.
func GoLeanRuntimeProcPin(depth int) (ids [8]int) {
	for i := 0; i < depth; i++ {
		ids[i] = runtime_procPin()
	}
	for i := 0; i < depth; i++ {
		runtime_procUnpin()
	}
	return ids
}
