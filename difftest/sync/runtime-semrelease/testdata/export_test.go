package sync

func GoLeanRuntimeSemrelease(permits uint32, handoff bool, skipframes int) uint32 {
	runtime_Semrelease(&permits, handoff, skipframes)
	return permits
}
