package runtime

// CaptureGoLeanPrintUint observes the normal runtime printing path
// without writing to process stderr. The allocation precedes the buffer swap.
func CaptureGoLeanPrintUint(value uint64) string {
	buf := make([]byte, 0, 20)
	gp := getg()
	saved := gp.writebuf
	gp.writebuf = buf
	defer func() { gp.writebuf = saved }()
	printuint(value)
	return string(gp.writebuf)
}
