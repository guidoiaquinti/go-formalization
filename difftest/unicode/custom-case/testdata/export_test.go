package unicode

func GoLeanCustomCase(selector int, r rune, ranges []CaseRange) (index int, converted rune, panicked bool, mapped rune, hadMapping bool) {
	span := lookupCaseRange(r, ranges)
	index = -1
	for i := range ranges {
		if span == &ranges[i] {
			index = i
			break
		}
	}
	mapped, hadMapping = to(selector, r, ranges)
	defer func() { panicked = recover() != nil }()
	converted = convertCase(selector, r, span)
	return
}
