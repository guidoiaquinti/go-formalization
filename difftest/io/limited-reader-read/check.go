package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type readerFunc func([]byte) (int, error)

func (f readerFunc) Read(p []byte) (int, error) { return f(p) }

type result struct {
	profile, want string
}

func main() {
	var input strings.Builder
	var rows []result
	failures := []error{nil, io.EOF, errors.New("fixture failure")}
	record := func(limit int64, size int, data []byte, tag int) {
		profile := fmt.Sprintf("limit=%d capacity=%d profile=%d data=%x", limit, size, tag, data)
		r := &io.LimitedReader{N: limit}
		buffer := bytes.Repeat([]byte{0xa5}, size+2)
		requested, calls := -1, 0
		r.R = readerFunc(func(p []byte) (int, error) {
			requested = len(p)
			calls++
			if r.N != limit {
				log.Fatalf("%s: reader observed limit=%d, want %d", profile, r.N, limit)
			}
			return copy(p, data), failures[tag]
		})
		n, err := r.Read(buffer[1 : 1+size])
		wantRequest, wantCount, wantTag, wantCalls := -1, 0, 1, 0
		if limit > 0 {
			wantRequest = int(min(limit, int64(size)))
			wantCount = min(wantRequest, len(data))
			wantTag, wantCalls = tag, 1
		}
		wantRemaining := limit - int64(wantCount)
		wantBuffer := bytes.Repeat([]byte{0xa5}, size+2)
		copy(wantBuffer[1:], data[:wantCount])
		if requested != wantRequest || calls != wantCalls || n != wantCount ||
			err != failures[wantTag] || r.N != wantRemaining || !bytes.Equal(buffer, wantBuffer) {
			log.Fatalf("%s: Go=(request:%d calls:%d n:%d err:%v remaining:%d buffer:%x), want (%d %d %d %v %d %x)",
				profile, requested, calls, n, err, r.N, buffer, wantRequest, wantCalls, wantCount, failures[wantTag], wantRemaining, wantBuffer)
		}
		fmt.Fprintf(&input, "%d %d %d %d\n", limit, size, len(data), tag)
		call := "none"
		if wantCalls != 0 {
			call = strconv.Itoa(wantRequest)
		}
		rows = append(rows, result{profile, fmt.Sprintf("%s %d %d %d", call, wantCount, wantTag, wantRemaining)})
	}
	for _, limit := range []int64{math.MinInt64, -1, 0, 1, 3, 4, math.MaxInt64} {
		for _, size := range []int{0, 3, 4} {
			for tag := range failures {
				record(limit, size, []byte{1, 2, 3}, tag)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 16800 {
			data := make([]byte, random.IntN(96))
			for i := range data {
				data[i] = byte(random.Uint32())
			}
			record(int64(random.IntN(105)-5), random.IntN(96), data, random.IntN(len(failures)))
		}
	}
	for i, got := range check.LeanRows("godiff-io-limited-reader-read", len(rows), strings.NewReader(input.String())) {
		row := rows[i]
		if got != row.want {
			log.Fatalf("%s: Lean=%q, want %q", row.profile, got, row.want)
		}
	}
	fmt.Printf("%d LimitedReader.Read cases matched in Go and Lean\n", len(rows))
}
