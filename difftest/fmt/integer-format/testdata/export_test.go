package fmt

func goLeanIntFormatter(buf *buffer, width, prec, flags int) fmt {
	f := fmt{buf: buf, fmtFlags: fmtFlags{
		widPresent: flags&1 != 0, precPresent: flags&2 != 0, minus: flags&4 != 0,
		zero: flags&8 != 0, plus: flags&32 != 0, space: flags&64 != 0, sharp: flags&128 != 0,
	}}
	if f.widPresent {
		f.wid = width
	}
	if f.precPresent {
		f.prec = prec
	}
	return f
}

func GoLeanFmtInteger(value uint64, width, prec, verb, flags int) (string, bool) {
	buf := buffer{':'}
	f := goLeanIntFormatter(&buf, width, prec, flags)
	base := [...]int{2, 8, 8, 10, 16, 16}[verb]
	digits := ldigits
	if verb == 5 {
		digits = udigits
	}
	f.fmtInteger(value, base, flags&16 != 0, rune("boOdxX"[verb]), digits)
	return string(buf), f.zero
}

func GoLeanFmt0x64(value uint64, width, prec, flags int, leading bool) (string, bool, bool) {
	p := pp{buf: buffer{':'}}
	p.fmt = goLeanIntFormatter(&p.buf, width, prec, flags)
	p.fmt0x64(value, leading)
	return string(p.buf), p.fmt.sharp, p.fmt.zero
}
