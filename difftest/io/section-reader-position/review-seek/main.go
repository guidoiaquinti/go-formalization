package main

import (
	"io"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	s := io.NewSectionReader(strings.NewReader(""), 5, 10)
	for _, c := range []struct {
		delta  int64
		origin int
		want   int64
	}{
		{2, io.SeekEnd, 12},
		{1, io.SeekCurrent, 13},
	} {
		position, err := s.Seek(c.delta, c.origin)
		if position != c.want || err != nil {
			log.Fatalf("Seek(%d, %d) = (%d, %v), want (%d, nil)", c.delta, c.origin, position, err, c.want)
		}
	}
	if got, err := s.Seek(-14, io.SeekCurrent); got != 0 || err == nil || err.Error() != "Seek: invalid offset" {
		log.Fatalf("below-base Seek = (%d, %v)", got, err)
	}
	if got, err := s.Seek(0, io.SeekCurrent); got != 13 || err != nil {
		log.Fatalf("cursor after failed seek = (%d, %v), want (13, nil)", got, err)
	}

	const row = "5 10 2 2 1 1 -14 1 0 1\n"
	const want = "ok 12 17 | ok 13 18 | offset 18 | ok 13 18"
	for _, got := range check.LeanRows("godiff-io-section-reader-position", 1, strings.NewReader(row)) {
		if got != want {
			log.Fatalf("seek sequence: Lean returned %q, want %q", got, want)
		}
	}
}
