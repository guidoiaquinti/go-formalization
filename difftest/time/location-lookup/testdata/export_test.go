package time

func GoLeanLocationLookup(c [15]int, sec int64) (int, string, bool, int, string, int, int64, int64, bool, int, bool) {
	name := func(n int) string { return []string{"A", "B", "UTC", "\xff"}[n] }
	z := []zone{{name: name(c[2]), offset: c[5], isDST: c[8]&1 != 0},
		{name: name(c[3]), offset: c[6], isDST: c[8]&2 != 0},
		{name: name(c[4]), offset: c[7], isDST: c[8]&4 != 0}}[:c[1]]
	l := &Location{name: "x\xff", zone: z, tx: []zoneTrans{{when: -3600, index: uint8(c[10])}, {when: 3600, index: uint8(c[11])}}[:c[9]],
		extend: []string{"", "EST5EDT,M3.2.0,M11.1.0", "UTC0", "bad"}[c[13]]}
	if c[12] >= 0 {
		l.cacheZone = &z[c[12]]
		l.cacheStart, l.cacheEnd = -3600, 3600
	}
	var ref *Location
	switch c[0] {
	case 1:
		ref = &utcLoc
	case 2:
		ref = l
	}
	tag := 9
	switch ref.get() {
	case &utcLoc:
		tag = 1
	case l:
		tag = 2
	}
	zn, off, begin, end, dst := ref.lookup(sec)
	named, ok := ref.lookupName(name(c[14]), sec)
	return tag, ref.String(), l.firstZoneUsed(), l.lookupFirstZone(), zn, off, begin, end, dst, named, ok
}
