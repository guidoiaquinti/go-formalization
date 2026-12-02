package main

import (
	"bytes"
	"crypto/cipher"
	"errors"
	"fmt"
	"log"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var (
	sentinel = errors.New("reader error")
	panics   = [2]*int{new(int), new(int)}
)

type typedError struct{}

func (*typedError) Error() string { return "typed nil error" }

type fixture struct {
	size, capacity, count, mode int
}

type reader struct {
	row   fixture
	calls int
}

func (r *reader) Read(dst []byte) (int, error) {
	r.calls++
	if len(dst) != r.row.size || cap(dst) != r.row.capacity {
		panic("wrong reader destination")
	}
	for i := range dst {
		dst[i] = byte(i + 1)
	}
	switch r.row.mode {
	case 1:
		return r.row.count, sentinel
	case 2:
		var err *typedError
		return r.row.count, err
	case 3:
		panic(panics[0])
	default:
		return r.row.count, nil
	}
}

type stream struct {
	reader *reader
	calls  int
}

func (s *stream) XORKeyStream(dst, src []byte) {
	s.calls++
	if s.reader.calls != 1 || len(src) != s.reader.row.count || len(dst) != len(src) {
		panic("wrong stream call")
	}
	for i := range src {
		if &dst[i] != &src[i] {
			panic("stream buffers do not alias")
		}
		dst[i] ^= 0xa5
	}
	if s.reader.row.mode == 4 {
		panic(panics[1])
	}
}

func invoke(r cipher.StreamReader, dst []byte) (n int, err error, raised any) {
	defer func() { raised = recover() }()
	n, err = r.Read(dst)
	return
}

func checkRow(row fixture, wire *bytes.Buffer) string {
	backing := bytes.Repeat([]byte{0xcc}, row.capacity)
	want := bytes.Clone(backing)
	for i := range row.size {
		want[i] = byte(i + 1)
	}
	fmt.Fprintf(wire, "%d %d", row.count, row.mode)
	for _, b := range want {
		fmt.Fprintf(wire, " %d", b)
	}
	fmt.Fprintln(wire)
	r := &reader{row: row}
	s := &stream{reader: r}
	n, err, raised := invoke(cipher.StreamReader{S: s, R: r}, backing[:row.size])
	status := ""
	calls := 0
	switch {
	case row.mode == 3 && raised == panics[0]:
		status = "panic:3"
	case row.count < 0 || row.count > row.capacity:
		if _, ok := raised.(runtime.Error); !ok {
			log.Fatalf("expected bounds panic for %+v, got %v", row, raised)
		}
		status = "bounds"
	default:
		calls = 1
		for i := range row.count {
			want[i] ^= 0xa5
		}
		if row.mode == 4 && raised == panics[1] {
			status = "panic:4"
		} else {
			var expected error
			errorName := "nil"
			switch row.mode {
			case 1:
				expected, errorName = sentinel, "error1"
			case 2:
				var nilError *typedError
				expected, errorName = nilError, "error2"
			}
			if row.mode >= 3 || raised != nil || n != row.count || err != expected {
				log.Fatalf("unexpected result for %+v: %d %v %v", row, n, err, raised)
			}
			status = fmt.Sprintf("%d:%s", n, errorName)
		}
	}
	if r.calls != 1 || s.calls != calls || !bytes.Equal(backing, want) {
		log.Fatalf("incorrect callbacks or output for %+v: %x, want %x", row, backing, want)
	}
	octets := make([]string, len(want))
	for i, b := range want {
		octets[i] = strconv.Itoa(int(b))
	}
	return fmt.Sprintf("%s|%d|%s", status, calls, strings.Join(octets, ","))
}

func main() {
	var wire bytes.Buffer
	var expected []string
	for capacity := range 4 {
		for size := 0; size <= capacity; size++ {
			for count := -1; count <= capacity+1; count++ {
				for mode := range 5 {
					expected = append(expected, checkRow(fixture{size, capacity, count, mode}, &wire))
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-cipher-stream-reader-read", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean stream reader cases matched\n", len(expected))
}
