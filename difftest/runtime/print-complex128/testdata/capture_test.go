package runtime

// CaptureGoLeanPrintComplex128 observes the normal runtime printing path
// without writing to process stderr. The allocation precedes the buffer swap.
func CaptureGoLeanPrintComplex128(value complex128) string {
	buf := make([]byte, 0, 51)
	gp := getg()
	saved := gp.writebuf
	gp.writebuf = buf
	defer func() { gp.writebuf = saved }()
	printcomplex128(value)
	return string(gp.writebuf)
}
