package fmt

import "strings"

func GoLeanFmtDoScanf(text, format string, args []any) (int, error) {
	s, old := newScanState(strings.NewReader(text), false, false)
	n, err := s.doScanf(format, args)
	s.free(old)
	return n, err
}
