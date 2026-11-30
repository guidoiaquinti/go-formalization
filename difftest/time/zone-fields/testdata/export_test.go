package time

func GoLeanZoneFields(wall, ext uint64, mode, west, east int, absolute uint64, full bool) (
	string, int, bool, [6]uint64, uint64, [7]int) {
	var loc *Location
	switch mode {
	case 0:
	case 1:
		loc = &utcLoc
	case 2:
		loc = &Location{name: "empty"}
	default:
		loc = &Location{name: "fixture", zone: []zone{{name: "before", offset: west}, {name: "after", offset: east, isDST: true}},
			tx: []zoneTrans{{when: 0, index: 1}}}
		if mode == 4 {
			loc.cacheStart, loc.cacheEnd, loc.cacheZone = -86400, 0, &loc.zone[0]
		}
		if mode == 5 {
			loc.cacheStart, loc.cacheEnd, loc.cacheZone = 0, 86400, &loc.zone[1]
		}
	}
	t := Time{wall: wall, ext: int64(ext), loc: loc}
	name, offset := t.Zone()
	start, end := t.ZoneBounds()
	tag := func(bound Time) uint64 {
		switch {
		case bound.loc == nil:
			return 0
		case bound.loc == &utcLoc:
			return 1
		case bound.loc == loc:
			return 3
		default:
			return 4
		}
	}
	h, minute, s := legacyAbsClock(absolute)
	y, m, d, yd := legacyAbsDate(absolute, full)
	return name, offset, t.IsDST(), [6]uint64{start.wall, uint64(start.ext), tag(start), end.wall, uint64(end.ext), tag(end)},
		legacyTimeTimeAbs(t), [7]int{h, minute, s, y, int(m), d, yd}
}
