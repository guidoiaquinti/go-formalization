package runtime

// CaptureGoLeanPrintUintptr supplies the width under the same lock used by
// runtime printing and captures its bytes without changing process stderr.
func CaptureGoLeanPrintUintptr(width int, value uintptr) string {
	buf := make([]byte, 0, 100)
	gp := getg()
	savedBuffer := gp.writebuf
	gp.writebuf = buf
	defer func() { gp.writebuf = savedBuffer }()

	printGoLeanUintptrAtWidth(width, value)
	return string(gp.writebuf)
}

func printGoLeanUintptrAtWidth(width int, value uintptr) {
	printlock()
	savedWidth := minhexdigits
	minhexdigits = width
	defer func() {
		minhexdigits = savedWidth
		printunlock()
	}()
	printuintptr(value)
}
