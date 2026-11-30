package runtime

func GoLeanSummaryIndexProfile() (uint64, bool, [5]uint, [5]uint) {
	return arenaBaseOffset, heapAddrBits == 48, levelShift, levelBits
}

func GoLeanSummaryIndex(level int, lo, hi uint64) [7]uint64 {
	a, b := addrsToSummaryRange(level, uintptr(lo), uintptr(hi))
	c, d := blockAlignSummaryRange(level, int(lo), int(hi))
	return [7]uint64{
		uint64(offAddrToLevelIndex(level, offAddr{uintptr(lo)})),
		uint64(levelIndexToOffAddr(level, int(lo)).addr()),
		uint64(a), uint64(b), uint64(c), uint64(d), uint64(maxSearchAddr().addr()),
	}
}

func GoLeanInvalidSummaryIndex(which, level int) {
	switch which {
	case 0:
		offAddrToLevelIndex(level, offAddr{})
	case 1:
		levelIndexToOffAddr(level, 0)
	case 2:
		addrsToSummaryRange(level, 0, 1)
	case 3:
		blockAlignSummaryRange(level, 0, 1)
	}
}
