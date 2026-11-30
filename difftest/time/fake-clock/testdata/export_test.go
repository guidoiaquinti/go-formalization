package time

func GoLeanFakeClockIsBubbled() bool {
	return runtimeIsBubbled()
}

func GoLeanFakeClockObserve() (int64, int64, int32, int64, bool) {
	nano := runtimeNano()
	sec, nsec, mono := runtimeNow()
	return nano, sec, nsec, mono, runtimeIsBubbled()
}
