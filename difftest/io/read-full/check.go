package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var failures = []error{nil, io.EOF, errors.New("fixture failure"), io.ErrUnexpectedEOF, io.ErrShortBuffer}

type step struct {
	data []byte
	tag  int
}

type scriptReader struct {
	steps    []step
	requests []int
}

func (r *scriptReader) Read(p []byte) (int, error) {
	r.requests = append(r.requests, len(p))
	if len(r.steps) == 0 {
		return 0, io.EOF
	}
	current := r.steps[0]
	r.steps = r.steps[1:]
	return copy(p, current.data), failures[current.tag]
}

func expected(size, threshold int, script []step) (data []byte, requests []int, failure int) {
	if threshold > size {
		return nil, nil, 4
	}
	failure = 1
	for _, read := range script {
		if len(data) >= threshold {
			break
		}
		requests = append(requests, size-len(data))
		data = append(data, read.data[:min(len(read.data), size-len(data))]...)
		if read.tag != 0 {
			failure = read.tag
			break
		}
	}
	if len(data) >= threshold {
		return data, requests, 0
	}
	if len(requests) == len(script) && (len(script) == 0 || script[len(script)-1].tag == 0) {
		requests = append(requests, size-len(data))
	}
	if failure == 1 && len(data) != 0 {
		failure = 3
	}
	return data, requests, failure
}

func main() {
	var input strings.Builder
	var rows []string
	record := func(mode, size, threshold int, script []step) {
		reader := &scriptReader{steps: script}
		buffer := bytes.Repeat([]byte{0xa5}, size+2)
		var n int
		var err error
		if mode == 0 {
			n, err = io.ReadFull(reader, buffer[1:1+size])
		} else {
			n, err = io.ReadAtLeast(reader, buffer[1:1+size], threshold)
		}
		data, requests, tag := expected(size, threshold, script)
		wantBuffer := bytes.Repeat([]byte{0xa5}, size+2)
		copy(wantBuffer[1:], data)
		if n != len(data) || err != failures[tag] || !bytes.Equal(buffer, wantBuffer) || !slices.Equal(reader.requests, requests) {
			log.Fatalf("mode=%d size=%d threshold=%d script=%v: Go=(%d, %v, %x, %v), want (%d, %v, %x, %v)",
				mode, size, threshold, script, n, err, buffer, reader.requests, len(data), failures[tag], wantBuffer, requests)
		}
		fmt.Fprint(&input, mode, " ", size, " ", threshold)
		for _, read := range script {
			fmt.Fprintf(&input, " %d %d", len(read.data), read.tag)
		}
		input.WriteByte('\n')
		rows = append(rows, fmt.Sprintf("%d %d", len(data), tag))
	}
	for _, size := range []int{0, 1, 3, 5} {
		for _, script := range [][]step{
			nil, {{nil, 0}, {[]byte{1, 2, 3}, 1}},
			{{[]byte{1, 2, 3}, 2}}, {{[]byte{1}, 0}, {[]byte{2, 3}, 0}},
		} {
			record(0, size, size, script)
			for _, threshold := range []int{math.MinInt, -1, 0, 1, size, size + 1, math.MaxInt} {
				record(1, size, threshold, script)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		thresholds := rand.New(rand.NewPCG(seed, 1))
		for range 16800 {
			script := make([]step, random.IntN(7))
			for i := range script {
				data := make([]byte, random.IntN(17))
				for j := range data {
					data[j] = byte(random.Uint32())
				}
				script[i] = step{data, random.IntN(3)}
			}
			size := random.IntN(64)
			record(0, size, size, script)
			record(1, size, thresholds.IntN(size+7)-3, script)
		}
	}
	for i, got := range check.LeanRows("godiff-io-read-full", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("%d combined ReadFull and ReadAtLeast cases matched in Go and Lean\n", len(rows))
}
