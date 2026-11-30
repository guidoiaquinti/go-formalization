package time

type GoLeanCivilParseObservation struct {
	Wall, Ext   uint64
	Tag, Offset int
	Err         error
}

func GoLeanCivilParse(kind, offset int, value string) [3]GoLeanCivilParseObservation {
	local := fixedZone("TST", offset)
	fallback := fixedZone("DEF", -1234)
	old := Local
	Local = local
	defer func() { Local = old }()
	layout := []string{DateOnly, TimeOnly, DateTime, "03:04:05 PM", DateTime + " MST", DateTime + " -07:00"}[kind]
	observe := func(t Time, err error) GoLeanCivilParseObservation {
		tag := 3
		switch t.loc {
		case nil:
			tag = 0
		case local:
			tag = 2
		case fallback:
			tag = 4
		}
		_, offset := t.Zone()
		return GoLeanCivilParseObservation{t.wall, uint64(t.ext), tag, offset, err}
	}
	return [3]GoLeanCivilParseObservation{observe(Parse(layout, value)), observe(ParseInLocation(layout, value, local)), observe(parse(layout, value, fallback, local))}
}
