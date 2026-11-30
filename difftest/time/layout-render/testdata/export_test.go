package time

func GoLeanLayoutRender(wall, ext uint64, mode, offset int, prefix, name, layout []byte) (string, []byte, []byte) {
	var loc *Location
	if mode != 0 {
		loc = fixedZone(string(name), offset)
	}
	t := Time{wall: wall, ext: int64(ext), loc: loc}
	return t.Format(string(layout)), t.AppendFormat(append([]byte(nil), prefix...), string(layout)),
		t.appendFormat(append([]byte(nil), prefix...), string(layout))
}
