package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type readerFunc func([]byte) (int, error)
type writerFunc func([]byte) (int, error)

func (f readerFunc) Read(p []byte) (int, error)  { return f(p) }
func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

type writerTo struct {
	io.Reader
	call func(io.Writer) (int64, error)
}

func (w *writerTo) WriteTo(dst io.Writer) (int64, error) { return w.call(dst) }

type readerFrom struct {
	io.Writer
	call func(io.Reader) (int64, error)
}

func (r *readerFrom) ReadFrom(src io.Reader) (int64, error) { return r.call(src) }

func copyBuffer(dst io.Writer, src io.Reader, scratch []byte) (n int64, err error, panicked bool) {
	defer func() {
		if raised := recover(); raised != nil {
			if raised == "empty buffer in CopyBuffer" {
				panicked = true
				return
			}
			panic(raised)
		}
	}()
	n, err = io.CopyBuffer(dst, src, scratch)
	return
}

func profile(data []byte, wt, rf bool, scratchLength int, buffered bool, failure error) string {
	var scratch []byte
	if buffered && scratchLength >= 0 {
		scratch = bytes.Repeat([]byte{0xa5}, scratchLength)
	}
	var src io.Reader
	var dst io.Writer
	reads, writes, from, to := 0, 0, 0, 0
	var output bytes.Buffer
	r := bytes.NewReader(data)
	bufferSize := 32 * 1024
	if scratch != nil {
		bufferSize = len(scratch)
	}
	src = readerFunc(func(p []byte) (int, error) {
		reads++
		if len(p) != bufferSize || (scratch != nil && &p[0] != &scratch[0]) {
			log.Fatalf("unexpected scratch storage: len=%d want %d", len(p), bufferSize)
		}
		n, readErr := r.Read(p)
		if r.Len() == 0 && failure != nil {
			readErr = failure
		}
		return n, readErr
	})
	dst = writerFunc(func(p []byte) (int, error) {
		writes++
		return output.Write(p)
	})
	if wt {
		src = &writerTo{src, func(got io.Writer) (int64, error) {
			to++
			// A ReaderFrom wrapper, when present, is comparable.
			if rf && got != dst {
				log.Fatal("WriterTo received a different destination")
			}
			return int64(len(data)), failure
		}}
	}
	if rf {
		dst = &readerFrom{dst, func(got io.Reader) (int64, error) {
			from++
			if wt && got != src {
				log.Fatal("ReaderFrom received a different source")
			}
			return int64(len(data)), failure
		}}
	}
	var n int64
	var err error
	var panicked bool
	if buffered {
		n, err, panicked = copyBuffer(dst, src, scratch)
	} else {
		n, err = io.Copy(dst, src)
	}
	if scratch != nil && len(scratch) == 0 {
		if !panicked || reads+writes+from+to != 0 {
			log.Fatal("empty scratch should panic before touching endpoints")
		}
		return "panic"
	}
	if panicked || n != int64(len(data)) || err != failure {
		log.Fatalf("copy=(%d, %v, %t), want (%d, %v, false)", n, err, panicked, len(data), failure)
	}
	if wt || rf {
		for _, b := range scratch {
			if b != 0xa5 {
				log.Fatal("fast path used the scratch buffer")
			}
		}
		if reads+writes != 0 || (wt && (to != 1 || from != 0)) || (!wt && (from != 1 || to != 0)) {
			log.Fatal("copy called the wrong fast path")
		}
		if wt {
			return "WriterTo"
		}
		return "ReaderFrom"
	}
	if from+to != 0 || reads == 0 || !bytes.Equal(output.Bytes(), data) {
		log.Fatalf("buffered copy produced %x, want %x", output.Bytes(), data)
	}
	return fmt.Sprintf("buffer %d", bufferSize)
}

func main() {
	var input strings.Builder
	var rows []string
	errFixture := errors.New("fixture read error")
	record := func(data []byte, wt, rf, fails bool, scratch int) {
		var failure error
		if fails {
			failure = errFixture
		}
		first := profile(data, wt, rf, -1, false, failure)
		second := profile(data, wt, rf, scratch, true, failure)
		tag := func(v bool) int {
			if v {
				return 1
			}
			return 0
		}
		fmt.Fprintf(&input, "%d %d %d\n", tag(wt), tag(rf), scratch)
		rows = append(rows, first+" | "+second)
	}
	for _, data := range [][]byte{nil, {1, 2, 3}} {
		for _, wt := range []bool{false, true} {
			for _, rf := range []bool{false, true} {
				for _, size := range []int{-1, 0, 1, 4} {
					for _, fails := range []bool{false, true} {
						record(data, wt, rf, fails, size)
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 16800 {
			data := make([]byte, random.IntN(96))
			for j := range data {
				data[j] = byte(random.Uint32())
			}
			record(data, random.IntN(2) == 1, random.IntN(2) == 1, random.IntN(2) == 1, random.IntN(34)-1)
		}
	}
	for i, got := range check.LeanRows("godiff-io-copy-dispatch", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("%d cases per Copy method matched in Go and Lean\n", len(rows))
}
