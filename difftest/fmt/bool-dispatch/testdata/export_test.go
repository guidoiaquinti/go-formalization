package fmt

import "reflect"

func GoLeanFmtBoolDispatch(value bool, width, prec int, verb rune, flags, mode int) string {
	p := pp{buf: buffer{':'}}
	p.fmt = fmt{buf: &p.buf, wid: width, prec: prec, fmtFlags: fmtFlags{
		widPresent: flags&1 != 0, precPresent: flags&2 != 0, minus: flags&4 != 0,
		zero: flags&8 != 0, plus: flags&16 != 0, space: flags&32 != 0, sharp: flags&64 != 0,
	}}
	if verb == 'v' {
		p.fmt.plusV, p.fmt.sharpV = p.fmt.plus, p.fmt.sharp
		p.fmt.plus, p.fmt.sharp = false, false
	}
	var arg any
	var reflected reflect.Value
	switch mode {
	case 0:
		arg = value
	case 1:
		reflected = reflect.ValueOf(value)
	}
	p.fmtBool(arg, reflected, value, verb)
	return string(p.buf)
}
