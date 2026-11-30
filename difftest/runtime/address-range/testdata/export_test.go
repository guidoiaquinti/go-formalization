package runtime

func GoLeanAddressRange(x, y, z uint64) ([5]uint64, [4]bool, uint64) {
	a, b := offAddr{uintptr(x)}, offAddr{uintptr(y)}
	r := addrRange{a, b}
	word := uintptr(z)
	return [5]uint64{uint64(a.add(word).addr()), uint64(a.sub(word).addr()),
			uint64(a.diff(b)), uint64(a.addr()), uint64(r.size())},
		[4]bool{a.lessThan(b), a.lessEqual(b), a.equal(b), r.contains(word)},
		arenaBaseOffset
}
