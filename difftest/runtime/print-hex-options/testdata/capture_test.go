package runtime

// CaptureGoLeanPrintHexOptions observes the normal runtime printing path
// without writing to process stderr. The allocation precedes the buffer swap.
func CaptureGoLeanPrintHexOptions(include0x bool, minDigits int, value uint64) string {
	buf := make([]byte, 0, 100)
	gp := getg()
	saved := gp.writebuf
	gp.writebuf = buf
	defer func() { gp.writebuf = saved }()
	printhexopts(include0x, minDigits, value)
	return string(gp.writebuf)
}
