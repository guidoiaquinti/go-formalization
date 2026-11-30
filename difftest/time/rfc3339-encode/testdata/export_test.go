package time

func GoLeanRFC3339Time(wall, ext uint64, utc bool, offset int) Time {
	var loc *Location
	if !utc {
		loc = FixedZone("test", offset)
	}
	return Time{wall: wall, ext: int64(ext), loc: loc}
}

func (t Time) GoLeanAppendRFC3339(b []byte, nanos bool) []byte {
	return t.appendFormatRFC3339(b, nanos)
}
func (t Time) GoLeanStrictRFC3339(b []byte) ([]byte, error) { return t.appendStrictRFC3339(b) }
func (t Time) GoLeanAppendTo(b []byte) ([]byte, error)      { return t.appendTo(b, "custom: ") }
