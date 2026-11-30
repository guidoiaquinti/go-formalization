package strconv

var (
	GoLeanFixedWidthFloat = fixedWidthFloat
	GoLeanFtoa32          = ftoa32
	GoLeanFtoa64          = ftoa64
)

func GoLeanShortFloat(m uint64, e int, narrow bool) (uint64, int) {
	if narrow {
		return shortFloat[float32](m, e)
	}
	return shortFloat[float64](m, e)
}
