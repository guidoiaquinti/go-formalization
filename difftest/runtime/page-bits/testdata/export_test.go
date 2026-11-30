package runtime

func GoLeanPageBitsProfile() int { return pallocChunkPages }

func GoLeanPageBits(input [8]uint64, i, n uint, mask uint64) ([4]uint64, [14][8]uint64) {
	var base pageBits
	copy(base[:], input[:])
	var scalars [4]uint64
	scalars = [4]uint64{uint64(base.get(i)), base.block64(i), uint64(base.popcntRange(i, n)), (*pallocBits)(&base).pages64(i)}
	var outputs [14][8]uint64
	for j := range outputs {
		b := base
		p := (*pallocBits)(&b)
		switch j {
		case 0:
			b.set(i)
		case 1:
			b.clear(i)
		case 2:
			b.setRange(i, n)
		case 3:
			b.clearRange(i, n)
		case 4:
			b.setAll()
		case 5:
			b.clearAll()
		case 6:
			b.setBlock64(i, mask)
		case 7:
			b.clearBlock64(i, mask)
		case 8:
			p.allocRange(i, n)
		case 9:
			p.allocAll()
		case 10:
			p.free1(i)
		case 11:
			p.free(i, n)
		case 12:
			p.freeAll()
		case 13:
			p.allocPages64(i, mask)
		}
		copy(outputs[j][:], b[:])
	}
	return scalars, outputs
}
