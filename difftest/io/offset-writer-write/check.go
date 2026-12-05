package main

import (
	"bytes"
	"errors"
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
	errFixture := errors.New("fixture write")
	record := func(base, relative int64, payload []byte, count, tag int) {
		profile := fmt.Sprintf("base=%d relative=%d input=%x count=%d tag=%d", base, relative, payload, count, tag)
		var failure error
		if tag != 0 {
			failure = errFixture
		}
		calls := 0
		wantOffset := int64(uint64(base) + uint64(relative))
		writer := io.NewOffsetWriter(writerAtFunc(func(p []byte, gotOffset int64) (int, error) {
			calls++
			if gotOffset != wantOffset || !bytes.Equal(p, payload) {
				log.Fatalf("%s: wrong delegated offset %d or bytes %x, want (%d, %x)", profile, gotOffset, p, wantOffset, payload)
			}
			return count, failure
		}), base)

		n, err := writer.WriteAt(payload, relative)
		at := fmt.Sprintf("%d %d %d %d", wantOffset, count, tag, base)
		if relative < 0 {
			if calls != 0 || n != 0 || err == nil || err.Error() != "Seek: invalid offset" {
				log.Fatalf("%s: negative WriteAt=(%d, %v) in %d calls", profile, n, err, calls)
			}
			at = fmt.Sprintf("none 0 2 %d", base)
		} else if calls != 1 || n != count || err != failure {
			log.Fatalf("%s: WriteAt=(%d, %v) in %d calls", profile, n, err, calls)
		}
		wantOffset = base
		before := calls
		n, err = writer.Write(payload)
		if calls != before+1 || n != count || err != failure {
			log.Fatalf("%s: Write=(%d, %v) in %d calls", profile, n, err, calls-before)
		}
		next := int64(uint64(base) + uint64(count))
		wantOffset = next
		before = calls
		_, _ = writer.Write(payload)
		if calls != before+1 {
			log.Fatalf("%s: cursor probe did not delegate once", profile)
		}
		fmt.Fprintf(&input, "%d %d %d %d\n", base, relative, count, tag)
		rows = append(rows, fmt.Sprintf("%s | %d %d %d %d", at, base, count, tag, next))
	}

	for _, base := range []int64{math.MinInt64, -1, 0, 1, math.MaxInt64} {
		for _, relative := range []int64{math.MinInt64, -1, 0, 1, math.MaxInt64} {
			record(base, relative, nil, 0, 0)
			record(base, relative, []byte{1, 2, 3}, 2, 1)
			record(base, relative, []byte{1, 2, 3}, 3, 0)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 16800 {
			payload := make([]byte, random.IntN(96))
			for i := range payload {
				payload[i] = byte(random.Uint32())
			}
			tag, count := random.IntN(2), len(payload)
			if tag != 0 {
				count = random.IntN(len(payload) + 1)
			}
			record(int64(random.Uint64()), int64(random.Uint64()), payload, count, tag)
		}
	}

	for i, got := range check.LeanRows("godiff-io-offset-writer-write", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("%d shared OffsetWriter.Write and WriteAt profiles matched in Go and Lean\n", len(rows))
}
