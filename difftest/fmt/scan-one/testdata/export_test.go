package fmt

import (
	"io"
	"strings"
)

func GoLeanFmtScanOne(text string, verb rune, destination any) (err error) {
	s := ss{rs: strings.NewReader(text), buf: buffer{':'}, ssave: ssave{argLimit: hugeWid}}
	defer errorHandler(&err)
	s.scanOne(verb, destination)
	// Returned byte slices must not alias the token accumulator.
	for i := range s.buf {
		s.buf[i] = 0xff
	}
	return nil
}

func GoLeanFmtScannerEOF() error {
	return GoLeanFmtScanOne("", 'v', scannerEOFForGoLean{})
}

type scannerEOFForGoLean struct{}

func (scannerEOFForGoLean) Scan(ScanState, rune) error { return io.EOF }
