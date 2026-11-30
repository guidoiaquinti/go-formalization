package time

func GoLeanCivilOperations(wall, ext uint64, mode, west, east int, fields [7]int, delta [3]int) (
	result [6]uint64, datePanic bool, isoYear, isoWeek int) {
	var loc *Location
	if mode == 1 {
		loc = &utcLoc
	} else if mode > 1 {
		loc = &Location{zone: []zone{{name: "before", offset: west}, {name: "after", offset: east}},
			tx: []zoneTrans{{when: 0, index: 1}}}
	}
	tag := func(t Time) uint64 {
		switch t.loc {
		case nil:
			return 0
		case &utcLoc:
			return 1
		case loc:
			return 3
		default:
			return 4
		}
	}
	t := Time{wall: wall, ext: int64(ext), loc: loc}
	added := t.AddDate(delta[0], delta[1], delta[2])
	result[3], result[4], result[5] = added.wall, uint64(added.ext), tag(added)
	isoYear, isoWeek = t.ISOWeek()
	defer func() {
		if p := recover(); p != nil {
			if p != "time: missing Location in call to Date" {
				panic(p)
			}
			datePanic = true
		}
	}()
	date := Date(fields[0], Month(fields[1]), fields[2], fields[3], fields[4], fields[5], fields[6], loc)
	result[0], result[1], result[2] = date.wall, uint64(date.ext), tag(date)
	return
}
