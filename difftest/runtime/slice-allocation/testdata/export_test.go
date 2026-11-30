package runtime

import "unsafe"

func goLeanSliceType(kind int) *_type {
	var v any
	switch kind {
	case 0:
		v = struct{}{}
	case 1:
		v = byte(0)
	case 2:
		v = uint64(0)
	case 3:
		v = (*uint64)(nil)
	}
	return efaceOf(&v)._type
}

func GoLeanSliceAllocations(kind int, length, capacity int64, widened bool) (size int, valid bool) {
	typ := goLeanSliceType(kind)
	var address unsafe.Pointer
	if widened {
		address = makeslice64(typ, length, capacity)
	} else {
		address = makeslice(typ, int(length), int(capacity))
	}
	size = int(typ.Size_) * int(capacity)
	switch kind {
	case 0:
		return size, address != nil
	case 1:
		for _, v := range unsafe.Slice((*byte)(address), int(capacity)) {
			if v != 0 {
				return size, false
			}
		}
	case 2:
		for _, v := range unsafe.Slice((*uint64)(address), int(capacity)) {
			if v != 0 {
				return size, false
			}
		}
	case 3:
		for _, v := range unsafe.Slice((**uint64)(address), int(capacity)) {
			if v != nil {
				return size, false
			}
		}
	}
	return size, address != nil
}

func GoLeanMakeSliceCopy(kind, length, fromlen int) (result []uint64, fresh bool) {
	typ := goLeanSliceType(kind)
	switch kind {
	case 0:
		var value struct{}
		return nil, makeslicecopy(typ, length, fromlen, unsafe.Pointer(&value)) != nil
	case 1:
		src := make([]byte, fromlen)
		for i := range src {
			src[i] = byte(i + 1)
		}
		p := makeslicecopy(typ, length, fromlen, unsafe.Pointer(unsafe.SliceData(src)))
		fresh = p != nil && (fromlen == 0 || p != unsafe.Pointer(&src[0]))
		for _, v := range unsafe.Slice((*byte)(p), length) {
			result = append(result, uint64(v))
		}
	case 2:
		src := make([]uint64, fromlen)
		for i := range src {
			src[i] = uint64(i + 1)
		}
		p := makeslicecopy(typ, length, fromlen, unsafe.Pointer(unsafe.SliceData(src)))
		fresh = p != nil && (fromlen == 0 || p != unsafe.Pointer(&src[0]))
		result = append(result, unsafe.Slice((*uint64)(p), length)...)
	case 3:
		src := make([]*uint64, fromlen)
		for i := range src {
			src[i] = new(uint64)
			*src[i] = uint64(i + 1)
		}
		p := makeslicecopy(typ, length, fromlen, unsafe.Pointer(unsafe.SliceData(src)))
		fresh = p != nil && (fromlen == 0 || p != unsafe.Pointer(&src[0]))
		for i, v := range unsafe.Slice((**uint64)(p), length) {
			if i < fromlen && v != src[i] || i >= fromlen && v != nil {
				fresh = false
			}
			n := uint64(0)
			if v != nil {
				n = *v
			}
			result = append(result, n)
		}
	}
	return
}

func GoLeanSliceCopy(width, dst, src, from, to int) (int, [32]byte) {
	var storage [32]byte
	for i := range storage {
		storage[i] = byte(i)
	}
	n := slicecopy(unsafe.Pointer(&storage[to]), dst, unsafe.Pointer(&storage[from]), src, uintptr(width))
	return n, storage
}

func GoLeanPanicMakeSliceLength() { panicmakeslicelen() }

func GoLeanPanicMakeSliceCapacity() { panicmakeslicecap() }
