package time

func GoLeanZoneSource(raw string, checkRoot bool) (bool, string, bool) {
	if !checkRoot {
		return containsDotDot(raw), "", false
	}
	root, ok := gorootZoneSource(raw)
	return containsDotDot(raw), root, ok
}
