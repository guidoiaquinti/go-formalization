package runtime

func GoLeanPackedPageSummaryProfile() uint {
	return logMaxPackedValue
}

func GoLeanPackedPageSummary(a, m, e, raw uint64) [7]uint64 {
	p := pallocSum(raw)
	x, y, z := p.unpack()
	return [7]uint64{uint64(packPallocSum(uint(a), uint(m), uint(e))),
		uint64(p.start()), uint64(p.max()), uint64(p.end()),
		uint64(x), uint64(y), uint64(z)}
}
