package time

func GoLeanDecodeRFC3339(raw []byte, mode, west, east int) ([3]uint64, int, bool) {
	var loc *Location
	if mode == 1 {
		loc = &utcLoc
	}
	if mode == 2 {
		loc = &Location{zone: []zone{{name: "before", offset: west}, {name: "after", offset: east}},
			tx: []zoneTrans{{when: 0, index: 1}}}
	}
	t, ok := parseRFC3339(raw, loc)
	other, otherOK := parseRFC3339(string(raw), loc)
	if t.wall != other.wall || t.ext != other.ext || ok != otherOK {
		panic("string and byte instantiations disagree")
	}
	tag := func(t Time) uint64 {
		switch {
		case t.loc == nil:
			return 0
		case t.loc == &utcLoc:
			return 1
		case t.loc == loc && loc != nil:
			return 2
		default:
			return 3
		}
	}
	_, offset := t.Zone()
	_, otherOffset := other.Zone()
	if tag(t) != tag(other) || offset != otherOffset {
		panic("string and byte location selections disagree")
	}
	return [3]uint64{t.wall, uint64(t.ext), tag(t)}, offset, ok
}
