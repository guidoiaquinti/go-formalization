package runtime

// CaptureGoLeanPrintFloat32 observes the normal runtime printing path
// without writing to process stderr. The allocation precedes the buffer swap.
func CaptureGoLeanPrintFloat32(value float32) string {
	buf := make([]byte, 0, 15)
	gp := getg()
	saved := gp.writebuf
	gp.writebuf = buf
	defer func() { gp.writebuf = saved }()
	printfloat32(value)
	return string(gp.writebuf)
}
