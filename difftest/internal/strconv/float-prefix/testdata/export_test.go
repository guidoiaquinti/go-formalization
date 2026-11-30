package strconv

func GoLeanFloatPrefix(input, prefix string) (int, uint64, int, bool) {
	value, consumed, ok := special(input)
	return commonPrefixLenIgnoreCase(input, prefix), float64bits(value), consumed, ok
}
