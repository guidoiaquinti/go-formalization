package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"math/rand/v2"
	"runtime"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type readerAtFunc func([]byte, int64) (int, error)

func (f readerAtFunc) ReadAt(p []byte, offset int64) (int, error) { return f(p, offset) }

func read(section *io.SectionReader, p []byte) (count int, err error, panicked bool) {
	defer func() {
		if raised := recover(); raised != nil {
			if failure, ok := raised.(runtime.Error); ok && strings.Contains(failure.Error(), "slice bounds out of range") {
				panicked = true
				return
			}
			panic(raised)
		}
	}()
	count, err = section.Read(p)
	return
}

func main() {
	var input strings.Builder
	var rows []string
	failures := []error{nil, io.EOF, errors.New("fixture read")}
	record := func(base, size int64, length, available, tag int) {
		profile := fmt.Sprintf("%d %d %d %d %d", base, size, length, available, tag)
		limit := math.MaxInt64 - size
		if size < 0 {
			limit = math.MinInt64 + (-(size + 1))
		}
		if base > limit {
			limit = math.MaxInt64
		} else {
			limit = base + size
		}
		wantCalls, wantLength, wantN, wantTag := 0, 0, 0, 1
		request, wantPanic := "none", false
		if base < limit {
			if room := int64(uint64(limit) - uint64(base)); room < 0 {
				wantPanic = true
			} else {
				wantCalls, wantLength, wantTag = 1, int(min(room, int64(length))), tag
				wantN = min(wantLength, available)
				request = fmt.Sprintf("%d %d", base, wantLength)
			}
		}
		calls := 0
		section := io.NewSectionReader(readerAtFunc(func(p []byte, offset int64) (int, error) {
			calls++
			if offset != base || len(p) != wantLength {
				log.Fatalf("%s: wrong delegated request (%d, %d)", profile, offset, len(p))
			}
			for i := range p[:wantN] {
				p[i] = 0x5a
			}
			return wantN, failures[tag]
		}), base, size)
		buffer := bytes.Repeat([]byte{0xa5}, length+2)
		n, err, panicked := read(section, buffer[1:1+length])
		position, seekErr := section.Seek(0, io.SeekCurrent)
		wantBuffer := bytes.Repeat([]byte{0xa5}, length+2)
		copy(wantBuffer[1:], bytes.Repeat([]byte{0x5a}, wantN))
		if panicked != wantPanic || (!panicked && (n != wantN || err != failures[wantTag])) ||
			calls != wantCalls || !bytes.Equal(buffer, wantBuffer) || seekErr != nil || position != int64(wantN) {
			log.Fatalf("%s: read=(%d, %v, panic=%t) calls=%d position=(%d, %v) buffer=%x, want (%d %v %t) calls=%d position=%d buffer=%x",
				profile, n, err, panicked, calls, position, seekErr, buffer, wantN, failures[wantTag], wantPanic, wantCalls, wantN, wantBuffer)
		}
		fmt.Fprintln(&input, profile)
		want := fmt.Sprintf("%s %d %d %d", request, wantN, wantTag, base+int64(wantN))
		if wantPanic {
			want = "bounds panic"
		}
		rows = append(rows, want)
	}
	for _, base := range []int64{math.MinInt64, -1, 0, 1, math.MaxInt64 - 2} {
		for _, size := range []int64{-1, 0, 1, 3, math.MaxInt64} {
			for _, length := range []int{0, 1, 4} {
				for tag := range failures {
					record(base, size, length, 2, tag)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 16800 {
			record(int64(random.Uint64()), int64(random.IntN(96)), random.IntN(96), random.IntN(96), random.IntN(3))
		}
	}
	for i, got := range check.LeanRows("godiff-io-section-reader-read", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("%d SectionReader.Read cases matched in Go and Lean\n", len(rows))
}
