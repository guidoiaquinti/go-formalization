package runtime

// CaptureGoLeanPrintSpace uses the goroutine-local print destination.
func CaptureGoLeanPrintSpace(prefix string, spare int) string {
	buf := make([]byte, len(prefix), len(prefix)+spare)
	copy(buf, prefix)
	gp := getg()
	saved := gp.writebuf
	gp.writebuf = buf
	defer func() { gp.writebuf = saved }()
	printsp()
	return string(gp.writebuf)
}
