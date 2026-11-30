package time

func GoLeanFractionFormat(code, digits, sep int) (int, int, byte) {
	return stdFracSecond(code, digits, sep), digitsLen(code), separator(code)
}

func GoLeanLeadingFraction(input string) (uint64, float64, string) {
	return leadingFraction(input)
}

func goLeanParseNanoseconds[T string | []byte](input T, count int) (value int, result string) {
	defer func() {
		if recover() != nil {
			result = "panic"
		}
	}()
	n, rangeIssue, err := parseNanoseconds(input, count)
	switch {
	case err == errBad && n == 0 && rangeIssue == "":
		return n, "delimiter"
	case err == errAtoi && n == 0 && rangeIssue == "":
		return n, "integer"
	case err == nil && rangeIssue == "fractional second":
		return n, "negative"
	case err == nil && rangeIssue == "":
		return n, "ok"
	default:
		return n, "unclassified"
	}
}

func GoLeanParseNanoseconds(input string, count int) (int, string, bool) {
	n, result := goLeanParseNanoseconds(input, count)
	raw := []byte(input)
	m, bytesResult := goLeanParseNanoseconds(raw[:len(raw):len(raw)], count)
	return n, result, m == n && bytesResult == result
}
