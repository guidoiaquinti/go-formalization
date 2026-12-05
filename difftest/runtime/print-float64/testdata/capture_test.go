package runtime

// CaptureGoLeanPrintFloat64 observes the normal runtime printing path
// without writing to process stderr. The allocation precedes the buffer swap.
func CaptureGoLeanPrintFloat64(value float64) string {
	buf := make([]byte, 0, 24)
	gp := getg()
	saved := gp.writebuf
	gp.writebuf = buf
	defer func() { gp.writebuf = saved }()
	printfloat64(value)
	return string(gp.writebuf)
}
