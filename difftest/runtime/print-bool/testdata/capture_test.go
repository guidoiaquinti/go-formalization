package runtime

// CaptureGoLeanPrintBool observes the normal runtime printing path
// without writing to process stderr. The allocation precedes the buffer swap.
func CaptureGoLeanPrintBool(value bool) string {
	buf := make([]byte, 0, 5)
	gp := getg()
	saved := gp.writebuf
	gp.writebuf = buf
	defer func() { gp.writebuf = saved }()
	printbool(value)
	return string(gp.writebuf)
}
