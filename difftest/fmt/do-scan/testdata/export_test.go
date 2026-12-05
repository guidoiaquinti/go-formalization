package fmt

import "strings"

func GoLeanFmtDoScan(text string, line bool, args []any) (int, error) {
	s, old := newScanState(strings.NewReader(text), !line, line)
	n, err := s.doScan(args)
	s.free(old)
	return n, err
}
