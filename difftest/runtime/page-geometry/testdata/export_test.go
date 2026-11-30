package runtime

func GoLeanPageGeometryProfile() [8]uint64 {
	return [8]uint64{arenaBaseOffset, pageSize, pallocChunkBytes, heapArenaBytes, pallocChunksL1Bits, pallocChunksL2Bits, arenaL1Bits, heapAddrBits}
}

func GoLeanPageGeometry(address, idx uint64) [9]uint64 {
	p, c, a := uintptr(address), chunkIdx(idx), arenaIdx(idx)
	return [9]uint64{uint64(chunkIndex(p)), uint64(chunkBase(c)), uint64(chunkPageIndex(p)),
		uint64(c.l1()), uint64(c.l2()), uint64(arenaIndex(p)), uint64(arenaBase(a)), uint64(a.l1()), uint64(a.l2())}
}
