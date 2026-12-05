package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type writerFunc func([]byte, int64) (int, error)

func (f writerFunc) WriteAt(p []byte, offset int64) (int, error) { return f(p, offset) }

func main() {
	short := errors.New("review short write")
	calls := 0
	wantOffsets := [...]int64{math.MinInt64, math.MaxInt64}
	w := io.NewOffsetWriter(writerFunc(func(p []byte, offset int64) (int, error) {
		if calls >= len(wantOffsets) || offset != wantOffsets[calls] || string(p) != "ab" {
			log.Fatalf("callback %d got (%q, %d)", calls, p, offset)
		}
		calls++
		return 1, short
	}), math.MaxInt64)

	if n, err := w.WriteAt([]byte("ab"), 1); n != 1 || err != short || calls != 1 {
		log.Fatalf("WriteAt got (%d, %v), calls %d", n, err, calls)
	}
	if n, err := w.Write([]byte("ab")); n != 1 || err != short || calls != 2 {
		log.Fatalf("Write after WriteAt got (%d, %v), calls %d", n, err, calls)
	}

	const row = "9223372036854775807 1 1 1\n"
	const want = "-9223372036854775808 1 1 9223372036854775807 | 9223372036854775807 1 1 -9223372036854775808"
	const movedRow = "7 10 2 9 1 1\n"
	wants := []string{want, "9 1 1 10"}
	if err := checkMovedCursor(short); err != nil {
		log.Fatal(err)
	}
	for i, got := range check.LeanRows("godiff-io-offset-writer-write", len(wants), strings.NewReader(row+movedRow)) {
		if got != wants[i] {
			log.Fatalf("WriteAt witness %d: Lean returned %q, want %q", i, got, wants[i])
		}
	}
}

func checkMovedCursor(short error) error {
	wrong := errors.New("wrong callback offset")
	calls := 0
	w := io.NewOffsetWriter(writerFunc(func(p []byte, offset int64) (int, error) {
		calls++
		if offset != 9 || string(p) != "ab" {
			return 0, wrong
		}
		return 1, short
	}), 7)
	if position, err := w.Seek(3, io.SeekStart); position != 3 || err != nil {
		return fmt.Errorf("moving cursor got (%d, %v)", position, err)
	}
	if n, err := w.WriteAt([]byte("ab"), 2); n != 1 || err != short || calls != 1 {
		return fmt.Errorf("offset-sensitive WriteAt got (%d, %v), calls %d", n, err, calls)
	}
	if position, err := w.Seek(0, io.SeekCurrent); position != 3 || err != nil {
		return fmt.Errorf("cursor after WriteAt got (%d, %v)", position, err)
	}
	return nil
}
