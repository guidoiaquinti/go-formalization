package runtime

func GoLeanScavengeBitmapProfile() (int, uint64) {
	var huge uint64
	if physHugePageSize > pageSize && physHugePageSize > physPageSize {
		huge = uint64(physHugePageSize / pageSize)
	}
	return pallocChunkPages, huge
}

func GoLeanFillAligned(word, width uint64) uint64 { return fillAligned(word, uint(width)) }

func GoLeanScavengeBitmap(allocated, scavenged [8]uint64, search, minimum, hint uint64) (uint, uint) {
	var m pallocData
	copy(m.pallocBits[:], allocated[:])
	copy(m.scavenged[:], scavenged[:])
	return m.findScavengeCandidate(uint(search), uintptr(minimum), uintptr(hint))
}
