package runtime

func GoLeanScavChunkDataProfile() (int, int, int) {
	return pallocChunkPages, logScavChunkInUseMax, int(scavChunkHiOccPages)
}
func GoLeanScavChunkData(raw, a, b, g, f, current, more, less uint64, force bool) (uint64, [4][4]uint64, uint64, bool, uint64, uint64, bool) {
	d := scavChunkData{inUse: uint16(a), lastInUse: uint16(b), gen: uint32(g), scavChunkFlags: scavChunkFlags(f)}
	describe := func(s scavChunkData) [4]uint64 {
		return [4]uint64{uint64(s.inUse), uint64(s.lastInUse), uint64(s.gen), uint64(s.scavChunkFlags)}
	}
	var atomic atomicScavChunkData
	atomic.value.Store(raw)
	loaded := atomic.load()
	atomic.store(d)
	afterStore := atomic.value.Load()
	e, n := d.scavChunkFlags, d.scavChunkFlags
	e.setEmpty()
	n.setNonEmpty()
	allocated, freed := d, d
	allocated.alloc(uint(more), uint32(current))
	freed.free(uint(less), uint32(current))
	return d.pack(), [4][4]uint64{describe(unpackScavChunkData(raw)), describe(loaded), describe(allocated), describe(freed)},
		afterStore, d.isEmpty(), uint64(e), uint64(n), d.shouldScavenge(uint32(current), force)
}
func GoLeanInvalidScavChunkData(mode string) {
	switch mode {
	case "1":
		d := scavChunkData{inUse: pallocChunkPages}
		d.alloc(1, 0)
	case "2":
		var d scavChunkData
		d.free(1, 0)
	}
}
