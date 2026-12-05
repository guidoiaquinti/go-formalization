package rand

// GoLeanNewSourceState observes the initialized private state before any
// advancement. The final bool checks fresh identity and the dynamic type.
func GoLeanNewSourceState(seed int64, checkFresh bool) (int, int, [rngLen]int64, bool) {
	first := NewSource(seed)
	source, ok := first.(*rngSource)
	if !ok {
		return 0, 0, [rngLen]int64{}, false
	}
	if _, ok := first.(Source64); !ok {
		return 0, 0, [rngLen]int64{}, false
	}
	if checkFresh {
		second := NewSource(seed)
		other, ok := second.(*rngSource)
		if !ok || source == other || *source != *other {
			return 0, 0, [rngLen]int64{}, false
		}
	}
	return source.tap, source.feed, source.vec, true
}
