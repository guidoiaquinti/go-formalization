package runtime

// CaptureGoLeanPrintString observes the normal runtime printing path
// without writing to process stderr. The allocation precedes the buffer swap.
func CaptureGoLeanPrintString(value string) string {
	buf := make([]byte, 0, len(value)+1)
	gp := getg()
	saved := gp.writebuf
	gp.writebuf = buf
	defer func() { gp.writebuf = saved }()
	printstring(value)
	return string(gp.writebuf)
}
