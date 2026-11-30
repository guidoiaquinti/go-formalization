package time

type GoLeanFixedZoneState struct {
	Name, ZoneName, Extension string
	Offset                    int
	Daylight                  bool
	When, Start, Stop         int64
	Index                     uint8
	Std, UTC                  bool
	Lookups                   [3]GoLeanFixedZoneLookup
}

type GoLeanFixedZoneLookup struct {
	Name        string
	Offset      int
	Start, Stop int64
	Daylight    bool
}

func GoLeanFixedZone(name string, offset int) (GoLeanFixedZoneState, GoLeanFixedZoneState, bool) {
	a, b := FixedZone(name, offset), FixedZone(name, offset)
	x, y := fixedZone(name, offset), fixedZone(name, offset)
	if x == y || x == a {
		panic("private fixed zone must allocate a new location")
	}
	extract := func(p *Location) GoLeanFixedZoneState {
		if len(p.zone) != 1 || len(p.tx) != 1 || p.cacheZone != &p.zone[0] {
			panic("fixed zone does not have canonical raw geometry")
		}
		z, t := p.zone[0], p.tx[0]
		out := GoLeanFixedZoneState{Name: p.name, ZoneName: z.name, Offset: z.offset, Daylight: z.isDST,
			When: t.when, Index: t.index, Std: t.isstd, UTC: t.isutc, Start: p.cacheStart, Stop: p.cacheEnd, Extension: p.extend}
		for i, sec := range [3]int64{alpha, 0, omega} {
			name, offset, start, end, dst := p.lookup(sec)
			out.Lookups[i] = GoLeanFixedZoneLookup{name, offset, start, end, dst}
		}
		return out
	}
	return extract(a), extract(x), a == b
}
