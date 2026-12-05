package runtime

import "unsafe"

// CaptureGoLeanPrintPointer supplies the width under the same lock used by
// runtime printing and captures its bytes without changing process stderr.
func CaptureGoLeanPrintPointer(width int, value unsafe.Pointer) string {
	buf := make([]byte, 0, 100)
	gp := getg()
	savedBuffer := gp.writebuf
	gp.writebuf = buf
	defer func() { gp.writebuf = savedBuffer }()

	printGoLeanPointerAtWidth(width, value)
	return string(gp.writebuf)
}

func printGoLeanPointerAtWidth(width int, value unsafe.Pointer) {
	printlock()
	savedWidth := minhexdigits
	minhexdigits = width
	defer func() {
		minhexdigits = savedWidth
		printunlock()
	}()
	printpointer(value)
}
