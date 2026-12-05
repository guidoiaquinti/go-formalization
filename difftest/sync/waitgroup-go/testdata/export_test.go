package sync

func GoLeanWaitGroupGoCount(group *WaitGroup) int32 {
	return int32(group.state.Load() >> 32)
}
