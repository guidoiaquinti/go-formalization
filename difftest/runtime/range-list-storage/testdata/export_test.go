package runtime

import "unsafe"

var goLeanRangeOldStat, goLeanRangeInitStat, goLeanRangeSourceStat, goLeanRangeDestinationStat sysMemStat

type GoLeanRangeStorage struct {
	Cap    int
	Total  uint64
	Ranges [][2]uint64
}

func goLeanDescribeRangeStorage(a addrRanges) GoLeanRangeStorage {
	out := GoLeanRangeStorage{Cap: cap(a.ranges), Total: uint64(a.totalBytes)}
	for _, r := range a.ranges {
		out.Ranges = append(out.Ranges, [2]uint64{uint64(r.base.addr()), uint64(r.limit.addr())})
	}
	return out
}

func GoLeanRangeStorageInit() (GoLeanRangeStorage, bool) {
	dst := addrRanges{ranges: make([]addrRange, 2, 3), totalBytes: 7, sysStat: &goLeanRangeOldStat}
	dst.init(&goLeanRangeInitStat)
	return goLeanDescribeRangeStorage(dst), dst.sysStat == &goLeanRangeInitStat && dst.ranges != nil
}

func GoLeanRangeListStorage(rs [][2]uint64, srcCap, dstCap int, lo, hi uint64) (GoLeanRangeStorage, GoLeanRangeStorage, bool, bool, uint64) {
	src := addrRanges{ranges: make([]addrRange, len(rs), srcCap), sysStat: &goLeanRangeSourceStat}
	for i, r := range rs {
		src.ranges[i] = makeAddrRange(arenaBaseOffset+uintptr(r[0]), arenaBaseOffset+uintptr(r[1]))
		src.totalBytes += uintptr(r[1] - r[0])
	}
	dst := addrRanges{ranges: make([]addrRange, min(1, dstCap), dstCap), totalBytes: 1, sysStat: &goLeanRangeDestinationStat}
	prev := unsafe.SliceData(dst.ranges)
	src.cloneInto(&dst)
	reuse := unsafe.SliceData(dst.ranges) == prev
	cloned := goLeanDescribeRangeStorage(dst)
	independent := dst.sysStat == &goLeanRangeDestinationStat
	if len(dst.ranges) > 0 {
		old := src.ranges[0].base.addr()
		dst.ranges[0].base = dst.ranges[0].base.add(1)
		independent = independent && src.ranges[0].base.addr() == old
	}
	if lo < hi {
		src.add(makeAddrRange(arenaBaseOffset+uintptr(lo), arenaBaseOffset+uintptr(hi)))
	}
	return cloned, goLeanDescribeRangeStorage(src), reuse, independent, arenaBaseOffset
}
func GoLeanFatalRangeListStorage() {
	var src addrRanges
	src.init(&goLeanRangeInitStat)
	src.add(makeAddrRange(arenaBaseOffset, arenaBaseOffset))
}
