package runtime

func GoLeanPallocDataProfile() int { return pallocChunkPages }

func GoLeanPallocData(allocated, scavenged [8]uint64, i, n uint) [2][16]uint64 {
	var base pallocData
	copy(base.pallocBits[:], allocated[:])
	copy(base.scavenged[:], scavenged[:])
	exact, all := base, base
	exact.allocRange(i, n)
	all.allocAll()
	var out [2][16]uint64
	for i, state := range []pallocData{exact, all} {
		copy(out[i][:8], state.pallocBits[:])
		copy(out[i][8:], state.scavenged[:])
	}
	return out
}
