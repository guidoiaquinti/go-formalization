package runtime

// CaptureGoLeanPrintedFunctionName observes the normal runtime printing path
// without writing to process stderr. The allocation precedes the buffer swap.
func CaptureGoLeanPrintedFunctionName(name string) string {
	buf := make([]byte, 0, len(name)+16)
	gp := getg()
	saved := gp.writebuf
	gp.writebuf = buf
	defer func() { gp.writebuf = saved }()
	printFuncName(name)
	return string(gp.writebuf)
}
