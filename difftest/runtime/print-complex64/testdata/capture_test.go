package runtime

// CaptureGoLeanPrintComplex64 observes the normal runtime printing path
// without writing to process stderr. The allocation precedes the buffer swap.
func CaptureGoLeanPrintComplex64(value complex64) string {
	buf := make([]byte, 0, 33)
	gp := getg()
	saved := gp.writebuf
	gp.writebuf = buf
	defer func() { gp.writebuf = saved }()
	printcomplex64(value)
	return string(gp.writebuf)
}
