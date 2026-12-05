package fmt

import "reflect"

func GoLeanFmtStringDispatch(text string, width, prec, flags int, verb rune) string {
	p := pp{buf: buffer{':'}}
	p.fmt = fmt{buf: &p.buf, wid: width, prec: prec, fmtFlags: fmtFlags{
		widPresent: flags&1 != 0, precPresent: flags&2 != 0, minus: flags&4 != 0,
		zero: flags&8 != 0, sharp: flags&16 != 0, plus: flags&32 != 0, space: flags&64 != 0,
	}}
	if verb == 'v' {
		p.fmt.plusV, p.fmt.sharpV = p.fmt.plus, p.fmt.sharp
		p.fmt.plus, p.fmt.sharp = false, false
	}
	p.fmtString(text, reflect.Value{}, text, verb)
	return string(p.buf)
}
