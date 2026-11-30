package runtime

import "unsafe"

type GoLeanRawStringViews struct {
	StringLength, SliceLength, Capacity     int
	Shared, Scratch, Initialized, Preserved bool
}

func goLeanObserveRawString(s string, b []byte, scratch *tmpBuf, size int) GoLeanRawStringViews {
	result := GoLeanRawStringViews{StringLength: len(s), SliceLength: len(b), Capacity: cap(b)}
	result.Shared = len(b) > 0 && unsafe.StringData(s) == &b[0]
	result.Scratch = scratch != nil && len(b) > 0 && &b[0] == &scratch[0]
	for i := range b {
		b[i] = byte(i*131 + 17)
	}
	result.Initialized = len(s) == len(b)
	for i := 0; i < len(s); i++ {
		result.Initialized = result.Initialized && s[i] == byte(i*131+17)
	}
	result.Preserved = true
	if scratch != nil {
		from := 0
		if result.Scratch {
			from = size
		}
		for _, b := range scratch[from:] {
			result.Preserved = result.Preserved && b == 0xa5
		}
	}
	return result
}

func GoLeanRawString(size int) GoLeanRawStringViews {
	s, b := rawstring(size)
	return goLeanObserveRawString(s, b, nil, size)
}

func GoLeanRawStringTmp(size int, present bool) GoLeanRawStringViews {
	var storage tmpBuf
	var scratch *tmpBuf
	if present {
		for i := range storage {
			storage[i] = 0xa5
		}
		scratch = &storage
	}
	s, b := rawstringtmp(scratch, size)
	return goLeanObserveRawString(s, b, scratch, size)
}

func GoLeanRawSlices(size int) (byteLen, byteCap, zeroBytes, runeLen, runeCap, zeroRunes int) {
	b := rawbyteslice(size)
	for _, v := range b[len(b):cap(b)] {
		if v == 0 {
			zeroBytes++
		}
	}
	r := rawruneslice(size)
	for _, v := range r[len(r):cap(r)] {
		if v == 0 {
			zeroRunes++
		}
	}
	return len(b), cap(b), zeroBytes, len(r), cap(r), zeroRunes
}

func GoLeanStringStruct(s *string) (same, dataMatches bool, size int) {
	h := stringStructOf(s)
	if s == nil {
		return h == nil, h == nil, 0
	}
	return unsafe.Pointer(h) == unsafe.Pointer(s),
		h.str == unsafe.Pointer(unsafe.StringData(*s)), h.len
}
