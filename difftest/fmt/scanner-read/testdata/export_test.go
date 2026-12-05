package fmt

import "bytes"

func GoLeanFmtScannerRead(maximum int, src string, dst []byte) (int, bool, int, error, int, error, string, bool) {
	s := ss{ssave: ssave{maxWid: maximum}}
	width, present := s.Width()
	before := bytes.Clone(dst)
	n, err := s.Read(dst)
	unchanged := bytes.Equal(before, dst)
	reader := stringReader(src)
	m, sourceErr := reader.Read(dst)
	return width, present, n, err, m, sourceErr, string(reader), unchanged
}

func GoLeanFmtScanStateRead(dst []byte) (int, error) {
	var s *ss
	return s.Read(dst)
}
