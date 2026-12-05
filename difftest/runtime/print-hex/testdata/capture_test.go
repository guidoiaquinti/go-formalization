package runtime

// CaptureGoLeanPrintHex supplies the width under the same lock used by
// runtime printing and captures its bytes without changing process stderr.
func CaptureGoLeanPrintHex(width int, value uint64) string {
	buf := make([]byte, 0, 100)
	gp := getg()
	savedBuffer := gp.writebuf
	gp.writebuf = buf
	defer func() { gp.writebuf = savedBuffer }()

	printGoLeanHexAtWidth(width, value)
	return string(gp.writebuf)
}

func printGoLeanHexAtWidth(width int, value uint64) {
	printlock()
	savedWidth := minhexdigits
	minhexdigits = width
	defer func() {
		minhexdigits = savedWidth
		printunlock()
	}()
	printhex(value)
}
