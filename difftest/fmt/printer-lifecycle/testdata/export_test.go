package fmt

import (
	"strconv"
	"strings"
	"sync"
)

var goLeanPrinterBuffer [65537]byte
var goLeanWrappedErrors [9]int

func GoLeanFmtPrinterLifecycle(flags, length, capacity, errors, errorCapacity int) (string, bool) {
	var old buffer
	cached := &pp{
		reordered: flags&1 != 0, goodArgNum: flags&2 != 0, panicking: flags&4 != 0,
		erroring: flags&8 != 0, wrapErrs: flags&16 != 0,
		fmt: fmt{buf: &old, wid: 37, prec: 19, fmtFlags: fmtFlags{
			widPresent: true, precPresent: true, minus: true, plus: true, sharp: true,
			space: true, zero: true, plusV: true, sharpV: true,
		}},
	}
	cached.fmt.intbuf[17] = 73
	if flags&32 == 0 {
		cached.buf = goLeanPrinterBuffer[:length:capacity]
	}
	if flags&64 == 0 {
		cached.wrappedErrs = goLeanWrappedErrors[:errors:errorCapacity]
	}
	fresh := func() any { return new(pp) }
	// The named overlay test runs serially. Avoid formatting through ppFree
	// while New returns the supplied object.
	ppFree = sync.Pool{New: func() any { return cached }}
	defer func() { ppFree = sync.Pool{New: fresh} }()
	p := newPrinter()
	fields := func(p *pp) string {
		pointer := 0
		if p.fmt.buf == &p.buf {
			pointer = 1
		}
		mask := 0
		for i, flag := range []bool{p.fmt.widPresent, p.fmt.precPresent, p.fmt.minus,
			p.fmt.plus, p.fmt.sharp, p.fmt.space, p.fmt.zero, p.fmt.plusV, p.fmt.sharpV} {
			if flag {
				mask |= 1 << i
			}
		}
		return strings.Join([]string{
			strconv.FormatBool(p.reordered), strconv.FormatBool(p.goodArgNum),
			strconv.FormatBool(p.panicking), strconv.FormatBool(p.erroring), strconv.FormatBool(p.wrapErrs),
			strconv.Itoa(pointer), strconv.Itoa(mask), strconv.Itoa(p.fmt.wid), strconv.Itoa(p.fmt.prec),
			strconv.Itoa(len(p.buf)), strconv.Itoa(cap(p.buf)), strconv.FormatBool(p.buf == nil),
			strconv.Itoa(len(p.wrappedErrs)), strconv.Itoa(cap(p.wrappedErrs)), strconv.FormatBool(p.wrappedErrs == nil),
		}, ",")
	}
	before := fields(p)
	p.free()
	return before + "|" + fields(p), p == cached && p.fmt.intbuf[17] == 73
}
