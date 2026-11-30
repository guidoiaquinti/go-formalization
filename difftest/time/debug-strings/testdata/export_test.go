package time

func GoLeanDebugStrings(wall, ext uint64, mode, offset int, name string) (string, string) {
	var loc *Location
	switch mode {
	case 1:
		loc = UTC
	case 2:
		// Configure Local through its exported Location pointer while keeping its
		// singleton identity. The oracle runs serially in a dedicated test process.
		old := Local
		loc = fixedZone(name, offset)
		Local = loc
		defer func() { Local = old }()
	case 3:
		loc = fixedZone(name, offset)
	}
	t := Time{wall: wall, ext: int64(ext), loc: loc}
	return t.String(), t.GoString()
}
