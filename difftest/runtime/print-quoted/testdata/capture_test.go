package runtime

// CaptureGoLeanPrintQuoted observes the normal runtime printing path
// without writing to process stderr. The allocation precedes the buffer swap.
func CaptureGoLeanPrintQuoted(value string) string {
	buf := make([]byte, 0, 6*len(value)+2)
	gp := getg()
	saved := gp.writebuf
	gp.writebuf = buf
	defer func() { gp.writebuf = saved }()
	printquoted(value)
	return string(gp.writebuf)
}
