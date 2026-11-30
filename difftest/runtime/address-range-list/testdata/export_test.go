package runtime

func GoLeanAddressRangeListOffset() uint64 { return arenaBaseOffset }
func GoLeanAddressRangeList(ranges [][2]uint64, query, count uint64) (int, bool, uintptr, bool, [2]uint64, [][2]uint64, [][2]uint64, uint64, uint64) {
	real := make([]addrRange, len(ranges))
	var total uintptr
	for i, r := range ranges {
		real[i] = makeAddrRange(arenaBaseOffset+uintptr(r[0]), arenaBaseOffset+uintptr(r[1]))
		total += uintptr(r[1] - r[0])
	}
	original := addrRanges{ranges: real, totalBytes: total}
	addr := arenaBaseOffset + uintptr(query)
	cut := addrRanges{ranges: append([]addrRange(nil), real...), totalBytes: total}
	last := addrRanges{ranges: append([]addrRange(nil), real...), totalBytes: total}
	removed := last.removeLast(uintptr(count))
	cut.removeGreaterEqual(addr)
	describe := func(s addrRanges) [][2]uint64 {
		out := make([][2]uint64, len(s.ranges))
		for i, r := range s.ranges {
			out[i] = [2]uint64{uint64(r.base.addr()), uint64(r.limit.addr())}
		}
		return out
	}
	var found uintptr
	var ok bool
	if len(ranges) > 0 {
		found, ok = original.findAddrGreaterEqual(addr)
	}
	return original.findSucc(addr), original.contains(addr), found, ok,
		[2]uint64{uint64(removed.base.addr()), uint64(removed.limit.addr())},
		describe(last), describe(cut), uint64(last.totalBytes), uint64(cut.totalBytes)
}
func GoLeanFatalAddressRangeList() {
	var empty addrRanges
	empty.findAddrGreaterEqual(arenaBaseOffset)
}
