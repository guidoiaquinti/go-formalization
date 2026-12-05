package fmt

func GoLeanFmtPrintSpacing(args []any) (string, string) {
	print := pp{buf: buffer{':'}}
	line := pp{buf: buffer{':'}}
	print.fmt.init(&print.buf)
	line.fmt.init(&line.buf)
	print.doPrint(args)
	line.doPrintln(args)
	return string(print.buf), string(line.buf)
}
