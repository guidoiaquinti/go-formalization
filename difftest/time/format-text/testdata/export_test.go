package time

func GoLeanTimeTextMatch(left, right string) (value bool, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return match(left, right), false
}

func GoLeanTimeFormatText(table []string, value, prefix string) (bool, int, string, string, bool, bool) {
	i, suffix, err := lookup(table, value)
	rest, skipErr := skip(value, prefix)
	sentinels := (err == nil || err == errBad) && (skipErr == nil || skipErr == errBad)
	return startsWithLowerCase(value), i, suffix, rest, skipErr == nil, sentinels
}
