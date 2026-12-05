package runtime

// CaptureGoLeanPrintInt observes the normal runtime printing path
// without writing to process stderr. The allocation precedes the buffer swap.
func CaptureGoLeanPrintInt(value int64) string {
	buf := make([]byte, 0, 20)
	gp := getg()
	saved := gp.writebuf
	gp.writebuf = buf
	defer func() { gp.writebuf = saved }()
	printint(value)
	return string(gp.writebuf)
}
