package main

import (
	"fmt"
	"io"
	"log"
	"math"
	"math/rand/v2"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type writerAtFunc func([]byte, int64) (int, error)

func (f writerAtFunc) WriteAt(p []byte, off int64) (int, error) { return f(p, off) }

func main() {
	var input strings.Builder
	var rows []string
	record := func(base int64, initial int, delta int64, whence int) {
		profile := fmt.Sprintf("base=%d initial=%d delta=%d whence=%d", base, initial, delta, whence)
		current := int64(uint64(base) + uint64(initial))
		wantCursor, wantPosition, outcome := current, int64(0), "whence"
		if whence == io.SeekStart || whence == io.SeekCurrent {
			origin := base
			if whence == io.SeekCurrent {
				origin = current
			}
			target := int64(uint64(origin) + uint64(delta))
			outcome = "offset"
			if target >= base {
				wantCursor, wantPosition, outcome = target, int64(uint64(target)-uint64(base)), "ok"
			}
		}

		var offsets []int64
		writer := io.NewOffsetWriter(writerAtFunc(func(p []byte, offset int64) (int, error) {
			offsets = append(offsets, offset)
			return len(p), nil
		}), base)
		if _, err := writer.Write(make([]byte, initial)); err != nil {
			log.Fatal(err)
		}
		position, err := writer.Seek(delta, whence)
		gotOutcome := "ok"
		if err != nil {
			gotOutcome = strings.TrimPrefix(err.Error(), "Seek: invalid ")
		}
		if len(offsets) != 1 || gotOutcome != outcome || position != wantPosition {
			log.Fatalf("%s: Go=(%d, %v) after %d writes, want (%d %s)", profile, position, err, len(offsets), wantPosition, outcome)
		}
		if _, err := writer.Write(nil); err != nil || len(offsets) != 2 || offsets[1] != wantCursor {
			log.Fatalf("%s: cursor write offsets=%v, err=%v, want [%d %d]", profile, offsets, err, base, wantCursor)
		}
		fmt.Fprintf(&input, "%d %d %d %d\n", base, current, delta, whence)
		rows = append(rows, fmt.Sprintf("%s %d %d", outcome, wantPosition, wantCursor))
	}
	for _, base := range []int64{math.MinInt64, -1, 0, 1, math.MaxInt64} {
		for _, delta := range []int64{math.MinInt64, -1, 0, 1, math.MaxInt64} {
			for _, whence := range []int{-1, 0, 1, 2} {
				record(base, 0, delta, whence)
				record(base, 2, delta, whence)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 16800 {
			record(int64(random.Uint64()), random.IntN(32), int64(random.Uint64()), random.IntN(4)-1)
		}
	}
	for i, got := range check.LeanRows("godiff-io-offset-writer-seek", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("%d OffsetWriter.Seek profiles matched in Go and Lean\n", len(rows))
}
