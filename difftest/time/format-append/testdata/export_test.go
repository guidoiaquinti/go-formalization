package time

func GoLeanAppendInteger(b []byte, value, width int) []byte {
	return appendInt(b, value, width)
}

func GoLeanAppendNanoseconds(b []byte, nanos, format int) []byte {
	return appendNano(b, nanos, format)
}

func GoLeanFractionTrimCode() int {
	return stdFracSecond9
}
