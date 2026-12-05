package fmt

import "reflect"

func GoLeanFmtIntegerDispatch(value uint64, width, prec int, verb rune, flags int) string {
	p := pp{buf: buffer{':'}}
	p.fmt = fmt{buf: &p.buf, fmtFlags: fmtFlags{
		widPresent: flags&1 != 0, precPresent: flags&2 != 0, minus: flags&4 != 0,
		zero: flags&8 != 0, plus: flags&32 != 0, space: flags&64 != 0, sharp: flags&128 != 0,
	}}
	if p.fmt.widPresent {
		p.fmt.wid = width
	}
	if p.fmt.precPresent {
		p.fmt.prec = prec
	}
	if verb == 'v' {
		p.fmt.plusV, p.fmt.sharpV = p.fmt.plus, p.fmt.sharp
		p.fmt.plus, p.fmt.sharp = false, false
	}
	signed := flags&16 != 0
	var arg any = value
	if signed {
		arg = int64(value)
	}
	p.fmtInteger(arg, reflect.Value{}, value, signed, verb)
	return string(p.buf)
}
