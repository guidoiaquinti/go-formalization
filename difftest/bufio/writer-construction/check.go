package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"math"
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type countedWriter struct {
	writer *strings.Builder
	calls  int
}

func (r *countedWriter) Write(p []byte) (int, error) {
	r.calls++
	return r.writer.Write(p)
}

// observe retains nil pointer failures and lets unrelated panics escape.
func observe(f func() string) (result string) {
	defer func() {
		if p := recover(); p != nil {
			if fmt.Sprint(p) != "runtime error: invalid memory address or nil pointer dereference" {
				panic(p)
			}
			result = "panic"
		}
	}()
	return f()
}

func main() {
	var input strings.Builder
	var expected []string
	var fixtures []string
	appendCase := func(kind, size, request int, fill bool, readerID, writerID int) {
		source := &countedWriter{writer: new(strings.Builder)}
		var existing *bufio.Writer
		var underlying io.Writer = source
		buffered := 0
		switch kind {
		case 0:
			size = 0
			if fill {
				underlying = nil
			}
		case 1:
			existing = new(bufio.Writer)
			if size != 0 {
				existing = bufio.NewWriterSize(source, size)
			}
			if fill && size != 0 {
				buffered = min(size, 129)
				if _, err := existing.WriteString(strings.Repeat("x", buffered)); err != nil {
					log.Fatal(err)
				}
			}
			underlying = existing
		case 2:
			underlying = existing // A typed nil *bufio.Writer.
		}
		before := source.calls
		render := func(r *bufio.Writer) string {
			reused := 0
			if r == existing {
				reused = 1
			}
			return fmt.Sprintf("%d %d %d", reused, r.Size(), r.Buffered())
		}
		constructorSpec := func(request int) string {
			if kind == 2 {
				return "panic"
			}
			if kind == 1 && request <= size {
				return fmt.Sprintf("1 %d %d", size, buffered)
			}
			if request <= 0 {
				request = 4096
			}
			return fmt.Sprintf("0 %d 0", request)
		}
		custom := observe(func() string { return render(bufio.NewWriterSize(underlying, request)) })
		def := observe(func() string { return render(bufio.NewWriter(underlying)) })
		sizeReceiver := existing
		if kind == 0 {
			sizeReceiver = new(bufio.Writer)
		}
		sizeOf := observe(func() string { return fmt.Sprint(sizeReceiver.Size()) })
		wantSize := fmt.Sprint(size)
		if kind == 2 {
			wantSize = "panic"
		}
		readRefs := []*bufio.Reader{nil, new(bufio.Reader), bufio.NewReaderSize(nil, 16)}
		writeRefs := []*bufio.Writer{nil, new(bufio.Writer), bufio.NewWriterSize(nil, 1)}
		pair := bufio.NewReadWriter(readRefs[readerID], writeRefs[writerID])
		if pair == nil || pair == bufio.NewReadWriter(readRefs[readerID], writeRefs[writerID]) {
			log.Fatal("NewReadWriter did not return a fresh nonnil result")
		}
		gotPair := fmt.Sprintf("%d %d", slices.Index(readRefs, pair.Reader), slices.Index(writeRefs, pair.Writer))
		row := fmt.Sprintf("%d %d %d %d %d %d", kind, size, buffered, request, readerID, writerID)
		got := custom + " | " + def + " | " + sizeOf + " | " + gotPair
		want := constructorSpec(request) + " | " + constructorSpec(4096) + " | " + wantSize + fmt.Sprintf(" | %d %d", readerID, writerID)
		if got != want || source.calls != before {
			log.Fatalf("input %s: Go %q, want %q; upstream calls %d, want %d", row, got, want, source.calls, before)
		}
		fmt.Fprintln(&input, row)
		fixtures = append(fixtures, row)
		expected = append(expected, want)
	}
	for _, request := range []int{math.MinInt, -1, 0, 1, 15, 16, 17, 127, 128, 129, 4095, 4096, 4097, 8192} {
		appendCase(0, 0, request, false, 0, 0)
		appendCase(0, 0, request, true, 1, 0)
		appendCase(2, 0, request, false, 0, 1)
		for _, size := range []int{0, 1, 15, 16, 128, 129, 4095, 4096, 4097, 8192} {
			for _, fill := range []bool{false, true} {
				appendCase(1, size, request, fill, size%3, 2)
			}
		}
	}
	for readerID := range 3 {
		for writerID := range 3 {
			appendCase(0, 0, 1, false, readerID, writerID)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			size := 1 + random.IntN(512)
			request := size + random.IntN(33) - 16
			appendCase(random.IntN(3), size, request, random.IntN(2) == 1, random.IntN(3), random.IntN(3))
		}
	}
	for i, got := range check.LeanRows("godiff-bufio-writer-construction", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("case %d (%s): Lean %q, want %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic writer construction and size cases matched\n", len(expected))
}
