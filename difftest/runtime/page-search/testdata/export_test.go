package runtime

func GoLeanPageSearchProfile() (int, int) { return pallocChunkPages, logMaxPackedValue }

func GoLeanPageSearch(input [8]uint64, need, start uint) [9]uint64 {
	var bitmap pallocBits
	copy(bitmap[:], input[:])
	a, b := bitmap.find(uintptr(need), start)
	c, d := bitmap.findSmallN(uintptr(min(need, 64)), start)
	e, f := bitmap.findLargeN(uintptr(max(need, 65)), start)
	return [9]uint64{uint64(bitmap.summarize()), uint64(findBitRange64(input[0], need)),
		uint64(bitmap.find1(start)), uint64(a), uint64(b), uint64(c), uint64(d), uint64(e), uint64(f)}
}
