package fmt

func GoLeanFmtTextQuote(data string, width, prec, flags int) string {
	buf := buffer{':'}
	f := fmt{buf: &buf, wid: width, prec: prec, fmtFlags: fmtFlags{
		widPresent: flags&1 != 0, precPresent: flags&2 != 0, minus: flags&4 != 0,
		zero: flags&8 != 0, sharp: flags&16 != 0, plus: flags&32 != 0,
	}}
	f.fmtQ(data)
	return string(buf)
}
