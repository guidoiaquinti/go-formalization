package runtime

// CaptureGoLeanPrintAnyCustomType calls the exact diagnostic helper using
// a scratch goroutine-local buffer that is restored on return.
func CaptureGoLeanPrintAnyCustomType(value any, capacity int) string {
	buf := make([]byte, 0, capacity)
	gp := getg()
	saved := gp.writebuf
	gp.writebuf = buf
	defer func() { gp.writebuf = saved }()
	printanycustomtype(value)
	return string(gp.writebuf)
}
