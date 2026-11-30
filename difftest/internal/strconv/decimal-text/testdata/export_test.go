package strconv

func GoLeanDecimalText(digits string, point int, negative, truncated bool) (string, int, int, bool) {
	value := decimal{nd: len(digits), dp: point, neg: negative, trunc: truncated}
	copy(value.d[:], digits)
	for i := len(digits); i < len(value.d); i++ {
		value.d[i] = 255
	}
	original := value.d
	before := value.String()
	trim(&value)
	return before, value.nd, value.dp, value.d == original && value.neg == negative && value.trunc == truncated
}

func GoLeanDigitZero(backing []byte, start, count int) int {
	return digitZero(backing[start : start+count])
}
