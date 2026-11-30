package time

type GoLeanTZifZone struct {
	Offset int
	DST    bool
	Name   string
}
type GoLeanTZifTransition struct {
	Seconds       int64
	Zone          uint8
	Standard, UTC bool
}
type GoLeanTZifResult struct {
	Name, Extend         string
	Zones                []GoLeanTZifZone
	Transitions          []GoLeanTZifTransition
	CacheStart, CacheEnd int64
	CacheZone            int
	Synthesized          GoLeanTZifZone
}

func GoLeanTZif(name string, data []byte) (result GoLeanTZifResult, malformed bool) {
	l, err := LoadLocationFromTZData(name, data)
	if err == errBadData && l == nil {
		return result, true
	}
	if err != nil || l == nil {
		panic("unexpected TZif result or error identity")
	}
	result.Name, result.Extend = l.name, l.extend
	for _, z := range l.zone {
		result.Zones = append(result.Zones, GoLeanTZifZone{z.offset, z.isDST, z.name})
	}
	for _, t := range l.tx {
		result.Transitions = append(result.Transitions, GoLeanTZifTransition{t.when, t.index, t.isstd, t.isutc})
	}
	result.CacheZone = -1
	result.CacheStart, result.CacheEnd = l.cacheStart, l.cacheEnd
	if l.cacheZone != nil {
		for i := range l.zone {
			if &l.zone[i] == l.cacheZone {
				result.CacheZone = i
			}
		}
		if result.CacheZone < 0 {
			result.CacheZone = -2
			z := l.cacheZone
			result.Synthesized = GoLeanTZifZone{z.offset, z.isDST, z.name}
		}
	} else if result.CacheStart != 0 || result.CacheEnd != 0 {
		panic("missing cache zone with nonzero range")
	}
	return result, false
}
