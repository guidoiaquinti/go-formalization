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

var (
	errRead  = errors.New("fixture read")
	errWrite = errors.New("fixture write")
)

type source struct {
	data []byte
	stop error
	read int
}

func (s *source) Read(p []byte) (int, error) {
	n := copy(p, s.data[s.read:])
	s.read += n
	if s.read == len(s.data) {
		return n, s.stop
	}
	return n, nil
}

func (*source) WriteTo(io.Writer) (int64, error) {
	panic("CopyN called the underlying source's WriteTo")
}

type destination struct {
	max     int
	failure error
	data    []byte
}

func (d *destination) Write(p []byte) (int, error) {
	n := min(len(p), d.max)
	d.data = append(d.data, p[:n]...)
	return n, d.failure
}

type readFromDestination struct {
	buffer bytes.Buffer
	called bool
}

func (d *readFromDestination) Write([]byte) (int, error) {
	panic("CopyN bypassed the destination's ReadFrom")
}

func (d *readFromDestination) ReadFrom(r io.Reader) (int64, error) {
	d.called = true
	return d.buffer.ReadFrom(r)
}

type row struct {
	profile, want string
}

func main() {
	var input strings.Builder
	var rows []row
	record := func(profile string, limit, delegated, got int64, tag int, err error) {
		errs := []error{nil, io.EOF, errRead, errWrite, io.ErrShortWrite}
		names := []string{"ok", "EOF", "read", "write", "short write"}
		// CopyN's public success condition is exactly n bytes written.
		// For normal compliant writers a short transfer without its own
		// error is necessarily an early EOF.
		expected := tag
		if delegated == limit {
			expected = 0
		} else if delegated < limit && tag == 0 {
			expected = 1
		}
		if got != delegated || err != errs[expected] {
			log.Fatalf("%s: Go=(%d, %v), want (%d, %v)", profile, got, err, delegated, errs[expected])
		}
		fmt.Fprintf(&input, "%d %d %d\n", limit, delegated, tag)
		rows = append(rows, row{profile, fmt.Sprintf("%d %s", delegated, names[expected])})
	}
	ordinary := func(data []byte, limit int64, maxWrite, mode int) {
		stop := io.EOF
		if mode == 1 {
			stop = errRead
		}
		dst := &destination{max: maxWrite}
		if mode == 2 {
			dst.failure = errWrite
		}
		src := &source{data: data, stop: stop}
		got, err := io.CopyN(dst, src, limit)
		read := int(min(int64(len(data)), max(0, limit)))
		written := min(read, maxWrite)
		tag := 0
		switch {
		case read > 0 && mode == 2:
			tag = 3
		case written < read:
			tag = 4
		case limit > 0 && read == len(data) && mode == 1:
			tag = 2
		}
		profile := fmt.Sprintf("source=%x limit=%d maxWrite=%d mode=%d", data, limit, maxWrite, mode)
		if src.read != read || !bytes.Equal(dst.data, data[:written]) {
			log.Fatalf("%s: read=%d output=%x, want read=%d output=%x", profile, src.read, dst.data, read, data[:written])
		}
		record(profile, limit, int64(written), got, tag, err)
	}
	for _, limit := range []int64{math.MinInt64, -1, 0, 1, 3, 4, math.MaxInt64} {
		for _, mode := range []int{0, 1, 2} {
			ordinary([]byte("abc"), limit, 3, mode)
		}
	}
	for _, limit := range []int64{-1, 0, 1, 3, 4} {
		src := &source{data: []byte("abc"), stop: io.EOF}
		dst := &readFromDestination{}
		got, err := io.CopyN(dst, src, limit)
		n := min(int64(len(src.data)), max(0, limit))
		if !dst.called || src.read != int(n) || !bytes.Equal(dst.buffer.Bytes(), src.data[:n]) {
			log.Fatalf("ReaderFrom limit=%d: called=%t read=%d output=%x", limit, dst.called, src.read, dst.buffer.Bytes())
		}
		record(fmt.Sprintf("ReaderFrom limit=%d", limit), limit, n, got, 0, err)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 16800 {
			data := make([]byte, random.IntN(96))
			for i := range data {
				data[i] = byte(random.Uint32())
			}
			ordinary(data, int64(random.IntN(110)-5), random.IntN(96), random.IntN(3))
		}
	}
	for i, got := range check.LeanRows("godiff-io-copy-n", len(rows), strings.NewReader(input.String())) {
		row := rows[i]
		if got != row.want {
			log.Fatalf("%s: Lean=%q, want %q", row.profile, got, row.want)
		}
	}
	fmt.Printf("%d CopyN cases matched in Go and Lean\n", len(rows))
}
