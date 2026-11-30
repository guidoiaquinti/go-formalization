package strconv

type GoLeanDecimalState struct {
	Digits              string
	Point               int
	Negative, Truncated bool
}

func GoLeanScaleDecimal(before GoLeanDecimalState, distance, short int, input string) (GoLeanDecimalState, GoLeanDecimalState, GoLeanDecimalState, GoLeanDecimalState, bool) {
	d := decimal{nd: len(before.Digits), dp: before.Point, neg: before.Negative, trunc: before.Truncated}
	copy(d.d[:], before.Digits)
	view := func(x decimal) GoLeanDecimalState {
		return GoLeanDecimalState{string(x.d[:x.nd]), x.dp, x.neg, x.trunc}
	}
	left, right, shifted, parsed := d, d, d, d
	if left.nd == 0 {
		left.d[0] = '1'
		left.nd = 1
	}
	leftShift(&left, uint(short))
	rightShift(&right, uint(short))
	shifted.Shift(distance)
	ok := parsed.set(input)
	return view(left), view(right), view(shifted), view(parsed), ok
}

var GoLeanPrefixIsLessThan = prefixIsLessThan
