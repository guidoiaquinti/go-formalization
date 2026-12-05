package fmt

func GoLeanPPState(width, precision int, widthPresent, precisionPresent bool, mask, flag int) (int, bool, int, bool, bool) {
	var p pp
	p.fmt.wid, p.fmt.prec = width, precision
	p.fmt.widPresent, p.fmt.precPresent = widthPresent, precisionPresent
	p.fmt.minus, p.fmt.plus, p.fmt.plusV = mask&1 != 0, mask&2 != 0, mask&4 != 0
	p.fmt.sharp, p.fmt.sharpV, p.fmt.space, p.fmt.zero = mask&8 != 0, mask&16 != 0, mask&32 != 0, mask&64 != 0
	w, hasW := p.Width()
	v, hasP := p.Precision()
	return w, hasW, v, hasP, p.Flag(flag)
}
