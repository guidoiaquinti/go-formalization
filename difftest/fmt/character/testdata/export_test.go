package fmt

func GoLeanFmtCharacter(value uint64, width, flags int) (string, string) {
	var buf buffer
	f := fmt{buf: &buf, wid: width, fmtFlags: fmtFlags{
		widPresent: flags&1 != 0, minus: flags&2 != 0, zero: flags&4 != 0, plus: flags&8 != 0,
	}}
	f.fmtC(value)
	plain := string(buf)
	buf = buf[:0]
	f.fmtQc(value)
	return plain, string(buf)
}
