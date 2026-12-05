package runtime

// CaptureGoLeanPrintSlice supplies the width under the same lock used by
// runtime printing and captures its bytes without changing process stderr.
func CaptureGoLeanPrintSlice(width int, value []byte) string {
	buf := make([]byte, 0, 128)
	gp := getg()
	savedBuffer := gp.writebuf
	gp.writebuf = buf
	defer func() { gp.writebuf = savedBuffer }()

	printGoLeanSliceAtWidth(width, value)
	return string(gp.writebuf)
}

func printGoLeanSliceAtWidth(width int, value []byte) {
	printlock()
	savedWidth := minhexdigits
	minhexdigits = width
	defer func() {
		minhexdigits = savedWidth
		printunlock()
	}()
	printslice(value)
}
