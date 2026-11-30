package strconv

func GoLeanDecimalRound(digits string, point, cut int, truncated bool, word uint64) (
	counts [4]int, points [4]int, backing [4]string, rise bool, integer uint64, preserves bool,
) {
	base := decimal{nd: len(digits), dp: point, neg: true, trunc: truncated}
	for i := range base.d {
		base.d[i] = 165
	}
	copy(base.d[:], digits)
	states := [4]decimal{base, base, base, base}
	states[0].Assign(word)
	states[1].RoundDown(cut)
	states[2].RoundUp(cut)
	states[3].Round(cut)
	window := max(20, len(digits))
	preserves = true
	for i, state := range states {
		counts[i], points[i], backing[i] = state.nd, state.dp, string(state.d[:window])
		if state.neg != base.neg || state.trunc != base.trunc {
			preserves = false
		}
		for j := window; j < len(state.d); j++ {
			if state.d[j] != base.d[j] {
				preserves = false
			}
		}
	}
	return counts, points, backing, shouldRoundUp(&base, cut), base.RoundedInteger(), preserves
}
