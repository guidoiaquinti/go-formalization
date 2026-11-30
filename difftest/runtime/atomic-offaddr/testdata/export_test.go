package runtime

func GoLeanAtomicOffAddr(raw, delta, expected uint64) ([5]uint64, bool, uint64) {
	var box atomicOffAddr
	box.a.Store(int64(raw))
	box.Clear()
	cleared := uint64(box.a.Load())
	box.a.Store(int64(raw))
	address := uintptr(delta) + arenaBaseOffset
	box.StoreMin(address)
	minimized := uint64(box.a.Load())
	box.a.Store(int64(raw))
	box.StoreUnmark(uintptr(expected)+arenaBaseOffset, address)
	unmarked := uint64(box.a.Load())
	box.a.Store(int64(raw))
	box.StoreMarked(address)
	set := uint64(box.a.Load())
	box.a.Store(int64(raw))
	loaded, marked := box.Load()
	return [5]uint64{cleared, minimized, unmarked, set, uint64(loaded)}, marked, arenaBaseOffset
}
