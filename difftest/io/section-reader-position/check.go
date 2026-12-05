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

type readerAtFunc func([]byte, int64) (int, error)

func (f readerAtFunc) ReadAt(p []byte, off int64) (int, error) { return f(p, off) }

func limitFor(base, size int64) int64 {
	threshold := math.MaxInt64 - size
	if size < 0 {
		threshold = math.MinInt64 + (-(size + 1))
	}
	if base > threshold {
		return math.MaxInt64
	}
	return int64(uint64(base) + uint64(size))
}

func main() {
	var input strings.Builder
	var rows []string
	failures := []error{nil, io.EOF, errors.New("fixture read")}
	record := func(base, size, delta int64, whence int, relative int64, length, tag int) {
		profile := fmt.Sprintf("%d %d %d %d %d %d %d", base, size, delta, whence, relative, length, tag)
		limit := limitFor(base, size)
		absoluteSize := int64(uint64(limit) - uint64(base))
		readCalls, readLength, readOffset := 0, 0, int64(0)
		reader := readerAtFunc(func(p []byte, offset int64) (int, error) {
			readCalls++
			readLength, readOffset = len(p), offset
			for i := range p {
				p[i] = 0x5a
			}
			return len(p), failures[tag]
		})
		section := io.NewSectionReader(reader, base, size)
		origin := base
		if whence == io.SeekEnd {
			origin = limit
		}
		cursor := int64(uint64(origin) + uint64(delta))
		wantSeek := "whence"
		position := int64(0)
		if whence >= 0 && whence <= 2 {
			wantSeek = "offset"
			if cursor >= base {
				position = int64(uint64(cursor) - uint64(base))
				wantSeek = fmt.Sprintf("ok %d", position)
			}
		}
		reported, seekErr := section.Seek(delta, whence)
		gotSeek := fmt.Sprintf("ok %d", reported)
		if seekErr != nil {
			gotSeek = strings.TrimPrefix(seekErr.Error(), "Seek: invalid ")
		}
		current, currentErr := section.Seek(0, io.SeekCurrent)
		if gotSeek != wantSeek || reported != position || currentErr != nil || current != position || readCalls != 0 {
			log.Fatalf("%s: Go seek=(%d, %v) cursor=(%d, %v), want %q and cursor %d", profile, reported, seekErr, current, currentErr, wantSeek, position)
		}
		buffer := bytes.Repeat([]byte{0xa5}, length+2)
		n, readErr := section.ReadAt(buffer[1:1+length], relative)
		wantN, wantTag, wantCalls, wantOffset := 0, 1, 0, int64(0)
		request := "none"
		if relative >= 0 && relative < absoluteSize {
			wantCalls = 1
			wantOffset = int64(uint64(base) + uint64(relative))
			wantN = int(min(int64(length), absoluteSize-relative))
			wantTag = tag
			if wantN != length && tag == 0 {
				wantTag = 1
			}
			request = fmt.Sprintf("%d %d", wantOffset, wantN)
		}
		wantBuffer := bytes.Repeat([]byte{0xa5}, length+2)
		copy(wantBuffer[1:], bytes.Repeat([]byte{0x5a}, wantN))
		current, currentErr = section.Seek(0, io.SeekCurrent)
		if n != wantN || readErr != failures[wantTag] || readCalls != wantCalls || readLength != wantN ||
			readOffset != wantOffset || !bytes.Equal(buffer, wantBuffer) || currentErr != nil || current != position {
			log.Fatalf("%s: Go read=(%d, %v) calls=%d request=(%d, %d) cursor=%d buffer=%x, want (%d %v) calls=%d request=%q cursor=%d buffer=%x",
				profile, n, readErr, readCalls, readOffset, readLength, current, buffer, wantN, failures[wantTag], wantCalls, request, position, wantBuffer)
		}
		fmt.Fprintln(&input, profile)
		rows = append(rows, fmt.Sprintf("%s | %s %d %d", wantSeek, request, wantN, wantTag))
	}
	for _, base := range []int64{math.MinInt64, -1, 0, 1, math.MaxInt64 - 2} {
		for _, size := range []int64{-1, 0, 3, math.MaxInt64} {
			for _, relative := range []int64{-1, 0, 1, 3, math.MaxInt64} {
				for _, whence := range []int{-1, 0, 1, 2} {
					record(base, size, relative, whence, relative, 4, (whence+1)>>1)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 16800 {
			base := int64(random.Uint64())
			size, delta, relative := int64(random.IntN(96)), int64(random.IntN(110)-5), int64(random.IntN(110)-5)
			if random.IntN(2) == 0 {
				delta = int64(random.Uint64())
			}
			record(base, size, delta, random.IntN(4)-1, relative, random.IntN(96), random.IntN(3))
		}
	}
	for i, got := range check.LeanRows("godiff-io-section-reader-position", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("%d shared SectionReader.Seek and ReadAt profiles matched in Go and Lean\n", len(rows))
}
