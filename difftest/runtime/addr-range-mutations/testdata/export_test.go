package runtime

func GoLeanAddrRangeMutations(op int, base, limit, x, y uint64) ([3]uint64, bool, uint64) {
	a := makeAddrRange(arenaBaseOffset+uintptr(base), arenaBaseOffset+uintptr(limit))
	var point uintptr
	var ok bool
	switch op {
	case 0:
		b := makeAddrRange(arenaBaseOffset+uintptr(x), arenaBaseOffset+uintptr(y))
		a = a.subtract(b)
	case 1:
		point, ok = a.takeFromFront(uintptr(x), uint8(y))
	case 2:
		point, ok = a.takeFromBack(uintptr(x), uint8(y))
	case 3:
		a = a.removeGreaterEqual(arenaBaseOffset + uintptr(x))
	}
	return [3]uint64{uint64(a.base.addr()), uint64(a.limit.addr()), uint64(point)}, ok, arenaBaseOffset
}
