package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"math"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var typedNil *bytes.Reader
	cases := []struct {
		reader                    io.ReaderAt
		base, length, limit, size int64
	}{
		{nil, 2, 3, 5, 3},
		{typedNil, math.MaxInt64 - 3, 10, math.MaxInt64, 3},
		{bytes.NewReader(nil), 7, 0, 7, 0},
		{nil, 2, -1, math.MaxInt64, math.MaxInt64 - 2},
		{typedNil, -1, math.MinInt64, math.MaxInt64, math.MinInt64},
	}
	var input strings.Builder
	var rows []string
	for i, c := range cases {
		section := io.NewSectionReader(c.reader, c.base, c.length)
		checkView := func() {
			reader, base, length := section.Outer()
			if reader != c.reader || base != c.base || length != c.length {
				log.Fatalf("case %d: Outer returned (%T, %d, %d), want (%T, %d, %d)",
					i, reader, base, length, c.reader, c.base, c.length)
			}
			if got := section.Size(); got != c.size {
				log.Fatalf("case %d: Size returned %d, want %d", i, got, c.size)
			}
		}
		checkView()
		if position, err := section.Seek(1, io.SeekStart); err != nil || position != 1 {
			log.Fatalf("case %d: move cursor returned %d and %v", i, position, err)
		}
		checkView()
		fmt.Fprintln(&input, i, c.base, c.length)
		rows = append(rows, fmt.Sprintf("%d %d %d %d %d | %d | %d %d %d",
			i, c.base, c.base, c.limit, c.length, c.size, i, c.base, c.length))
	}
	for i, line := range check.LeanRows("godiff-io-new-section-reader", len(rows), strings.NewReader(input.String())) {
		if line != rows[i] {
			log.Fatalf("case %d: Lean section state and views returned %q, want %q", i, line, rows[i])
		}
	}
	fmt.Println("5 Go and Lean section constructor, Size and Outer controls passed")
}
