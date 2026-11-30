package runtime

import "unsafe"

type GoLeanIntegerBox struct {
	Value  uint64
	Static bool
	Offset uintptr
	Fresh  bool
}

func GoLeanIntegerBoxes(value uint64) [3]GoLeanIntegerBox {
	v16, v32 := uint16(value), uint32(value)
	a, b, c := convT16(v16), convT32(v32), convT64(value)
	a2, b2, c2 := convT16(v16), convT32(v32), convT64(value)
	describe := func(value uint64, p, again unsafe.Pointer) GoLeanIntegerBox {
		r := GoLeanIntegerBox{Value: value, Fresh: p != again}
		if value < uint64(len(staticuint64s)) {
			base := uintptr(unsafe.Pointer(&staticuint64s[value]))
			delta := uintptr(p) - base
			r.Static = delta < 8
			if r.Static {
				r.Offset = delta
			}
		}
		return r
	}
	return [3]GoLeanIntegerBox{
		describe(uint64(*(*uint16)(a)), a, a2),
		describe(uint64(*(*uint32)(b)), b, b2),
		describe(*(*uint64)(c), c, c2),
	}
}

type GoLeanTypedBoxes struct {
	Number, Other uint64
	Pointee       *uint64
	Copied        bool
}

func GoLeanBoxTyped(number, other uint64, present bool) (typed, raw GoLeanTypedBoxes) {
	type withPointer struct {
		number uint64
		p      *uint64
	}
	type words struct{ number, other uint64 }
	source := withPointer{number: number}
	if present {
		source.p = new(uint64)
		*source.p = other
	}
	chosen := source.p
	var a any = source
	t := efaceOf(&a)._type
	result := (*withPointer)(convT(t, unsafe.Pointer(&source)))
	source.number, source.p = ^number, nil
	typed = GoLeanTypedBoxes{Number: result.number, Pointee: result.p, Copied: result != &source && result.p == chosen}
	unboxed := words{number, other}
	var b any = unboxed
	r := (*words)(convTnoptr(efaceOf(&b)._type, unsafe.Pointer(&unboxed)))
	unboxed.number, unboxed.other = ^number, ^other
	raw = GoLeanTypedBoxes{Number: r.number, Other: r.other, Copied: r != &unboxed}
	return
}

func GoLeanBoxHeaders(str string, buf []byte) (stringZero, stringShared, sliceZero, sliceShared, headersValid bool, boxedString string, boxedSlice []byte) {
	x := convTstring(str)
	y := convTslice(buf)
	boxedString, boxedSlice = *(*string)(x), *(*[]byte)(y)
	stringZero = x == unsafe.Pointer(&zeroVal[0])
	sliceZero = y == unsafe.Pointer(&zeroVal[0])
	stringShared = len(str) > 0 && unsafe.StringData(str) == unsafe.StringData(boxedString)
	sliceShared = buf != nil && unsafe.SliceData(buf) == unsafe.SliceData(boxedSlice)
	headersValid = (x == convTstring(str)) == stringZero && (y == convTslice(buf)) == sliceZero
	return
}
