package time

type GoLeanRFCObservation struct {
	Wall, Ext   uint64
	Tag, Offset int
	Err         error
}

func GoLeanRFCUnmarshal(raw, json []byte, localOffset int) [3]GoLeanRFCObservation {
	local := fixedZone("fixture", localOffset)
	old := Local
	Local = local
	defer func() { Local = old }()
	before := Time{wall: 123456789, ext: 62135596800}
	text, jsonTime := before, before
	strict, strictErr := parseStrictRFC3339(raw)
	textErr := text.UnmarshalText(raw)
	jsonErr := jsonTime.UnmarshalJSON(json)
	observe := func(t Time, err error) GoLeanRFCObservation {
		tag := 3
		switch t.loc {
		case nil:
			tag = 0
		case &utcLoc:
			tag = 1
		case local:
			tag = 2
		}
		_, off := t.Zone()
		return GoLeanRFCObservation{t.wall, uint64(t.ext), tag, off, err}
	}
	return [3]GoLeanRFCObservation{observe(strict, strictErr), observe(text, textErr), observe(jsonTime, jsonErr)}
}
