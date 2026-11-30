package runtime

import "internal/runtime/gc"

var goLeanGeometrySpan mspan

func GoLeanSpanGeometry(base, elem, mult, p, raw, flag uint64) ([6]uint64, bool) {
	s := &goLeanGeometrySpan
	s.startAddr, s.elemsize, s.divMul = uintptr(base), uintptr(elem), uint32(mult)
	c := spanClass(raw)
	return [6]uint64{uint64(s.base()), uint64(s.divideByElemSize(uintptr(p))), uint64(s.objIndex(uintptr(p))),
		uint64(s.objBase(uintptr(p))), uint64(makeSpanClass(uint8(raw), flag != 0)), uint64(c.sizeclass())}, c.noscan()
}

func GoLeanSpanGeometryClassRows() (int, bool) {
	n := 0
	for i, size := range gc.SizeClassToSize {
		if size == 0 {
			continue
		}
		const start = 8192
		width := uintptr(size)
		limit := uintptr(gc.SizeClassToNPages[i]) * pageSize
		s := &goLeanGeometrySpan
		s.startAddr, s.elemsize, s.divMul = start, width, gc.SizeClassToDivMagic[i]
		for _, p := range [...]uintptr{0, 1, width - 1, width, width + 1, limit - 1, limit} {
			n++
			if s.divideByElemSize(p) != p/width || s.objIndex(start+p) != p/width ||
				s.objBase(start+p) != start+p/width*width {
				return n, false
			}
		}
	}
	return n, true
}
