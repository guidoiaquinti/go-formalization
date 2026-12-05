package unicode

func GoLeanReviewConvertCase(selector int, r rune, span *CaseRange) (mapped rune, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return convertCase(selector, r, span), false
}
