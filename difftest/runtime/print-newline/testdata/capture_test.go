package runtime

// CaptureGoLeanPrintNewline uses the goroutine-local print destination.
func CaptureGoLeanPrintNewline(prefix string, spare int) string {
	buf := make([]byte, len(prefix), len(prefix)+spare)
	copy(buf, prefix)
	gp := getg()
	saved := gp.writebuf
	gp.writebuf = buf
	defer func() { gp.writebuf = saved }()
	printnl()
	return string(gp.writebuf)
}
