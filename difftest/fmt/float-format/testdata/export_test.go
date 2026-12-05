package fmt

import (
	"math"
	"reflect"
)

func goLeanFloatFormatState(buf *buffer, width, prec, flags int) fmt {
	return fmt{buf: buf, fmtFlags: fmtFlags{
		widPresent: flags&1 != 0, precPresent: flags&2 != 0, minus: flags&4 != 0,
		zero: flags&8 != 0, plus: flags&16 != 0, space: flags&32 != 0, sharp: flags&64 != 0,
	}, wid: width, prec: prec}
}

func GoLeanFmtFloatFormat(word uint64, size int, verb rune, width, prec, flags int) (string, bool) {
	buf := buffer{':'}
	f := goLeanFloatFormatState(&buf, width, prec, flags)
	defaultPrecision := -1
	if verb == 'f' || verb == 'e' || verb == 'E' {
		defaultPrecision = 6
	}
	f.fmtFloat(math.Float64frombits(word), size, verb, defaultPrecision)
	return string(buf), f.zero
}

func GoLeanFmtFloatDispatch(word, imaginary uint64, size int, verb rune, width, prec, flags int) (string, string, bool) {
	newPrinter := func() *pp {
		p := &pp{buf: buffer{':'}}
		p.fmt = goLeanFloatFormatState(&p.buf, width, prec, flags)
		if verb == 'v' {
			p.fmt.plusV, p.fmt.sharpV = p.fmt.plus, p.fmt.sharp
			p.fmt.plus, p.fmt.sharp = false, false
		}
		return p
	}
	realPart, imagPart := math.Float64frombits(word), math.Float64frombits(imaginary)
	z := complex(realPart, imagPart)
	var farg any = realPart
	var zarg any = z
	if size == 32 {
		farg, zarg = float32(realPart), complex64(z)
	}
	p, c := newPrinter(), newPrinter()
	p.fmtFloat(farg, reflect.Value{}, realPart, size, verb)
	c.fmtComplex(zarg, reflect.Value{}, z, 2*size, verb)
	return string(p.buf), string(c.buf), c.fmt.plus
}
