package fmt

func GoLeanFmtPrintArg(arg any, verb rune, sharp bool) string {
	p := pp{buf: buffer{':'}}
	p.fmt.init(&p.buf)
	p.fmt.sharpV = sharp
	p.printArg(arg, verb)
	return string(p.buf)
}
