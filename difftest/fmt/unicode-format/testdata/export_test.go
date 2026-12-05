package fmt

func GoLeanFmtUnicode(value uint64, width, prec, flags int) (string, bool) {
	buf := buffer{':'}
	f := fmt{buf: &buf, wid: width, prec: prec, fmtFlags: fmtFlags{
		widPresent: flags&1 != 0, precPresent: flags&2 != 0, minus: flags&4 != 0,
		zero: flags&8 != 0, sharp: flags&16 != 0,
	}}
	f.fmtUnicode(value)
	return string(buf), f.zero
}
