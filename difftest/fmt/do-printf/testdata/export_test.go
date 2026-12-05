package fmt

func GoLeanFmtDoPrintf(format string, args []any) (string, bool, []int) {
	p := pp{buf: buffer{':'}}
	p.fmt.init(&p.buf)
	p.doPrintf(format, args)
	return string(p.buf), p.reordered, p.wrappedErrs
}
