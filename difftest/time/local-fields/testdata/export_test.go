package time

func GoLeanLocalFields(wall, ext uint64, mode, west, east int) (uint64, uint64, string, int, [14]int) {
	var loc *Location
	switch mode {
	case 0:
	case 1:
		loc = &utcLoc
	case 2:
		loc = &Location{name: "empty"}
	default:
		loc = &Location{name: "fixture", zone: []zone{{name: "before", offset: west}, {name: "after", offset: east}},
			tx: []zoneTrans{{when: 0, index: 1}}}
		if mode == 4 {
			loc.cacheStart, loc.cacheEnd, loc.cacheZone = -86400, 0, &loc.zone[0]
		}
		if mode == 5 {
			loc.cacheStart, loc.cacheEnd, loc.cacheZone = 0, 86400, &loc.zone[1]
		}
	}
	t := Time{wall: wall, ext: int64(ext), loc: loc}
	name, offset, zoneAbs := t.locabs()
	y, m, d := t.Date()
	h, minute, second := t.Clock()
	return uint64(t.absSec()), uint64(zoneAbs), name, offset,
		[14]int{y, int(m), d, t.Year(), int(t.Month()), t.Day(), int(t.Weekday()), t.YearDay(),
			h, minute, second, t.Hour(), t.Minute(), t.Second()}
}
