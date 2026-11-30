package time

func GoLeanBinaryEncodeTime(wall, ext uint64, utc bool, offset int) Time {
	var loc *Location
	if !utc {
		loc = FixedZone("fixture", offset)
	}
	return Time{wall: wall, ext: int64(ext), loc: loc}
}

func GoLeanBinaryDecodeTime(data []byte, offset int, gob bool) ([3]uint64, int, error) {
	saved := Local
	Local = FixedZone("binary-local", offset)
	defer func() { Local = saved }()
	t := Time{ext: 12345, wall: 678, loc: Local}
	before := t
	var err error
	if gob {
		err = t.GobDecode(data)
	} else {
		err = t.UnmarshalBinary(data)
	}
	if err != nil && t != before {
		panic("decoder changed receiver on failure")
	}
	var tag uint64
	switch {
	case t.loc == nil:
		tag = 0
	case t.loc == Local:
		tag = 2
	default:
		tag = 3
	}
	_, o := t.Zone()
	return [3]uint64{t.wall, uint64(t.ext), tag}, o, err
}
