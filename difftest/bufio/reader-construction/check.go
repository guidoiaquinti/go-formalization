package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"math"
	"math/rand/v2"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type countedReader struct {
	reader *strings.Reader
	calls  int
}

func (r *countedReader) Read(p []byte) (int, error) {
	r.calls++
	return r.reader.Read(p)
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
	data := strings.Repeat("x", 129)
	var input strings.Builder
	var expected []string
	var fixtures []string
	appendCase := func(kind, size, request int, fill bool) {
		source := &countedReader{reader: strings.NewReader(data)}
		var existing *bufio.Reader
		var underlying io.Reader = source
		buffered := 0
		switch kind {
		case 0:
			size = 0
			if fill {
				underlying = nil
			}
		case 1:
			existing = new(bufio.Reader)
			if size != 0 {
				existing = bufio.NewReaderSize(source, size)
			}
			if fill && size != 0 {
				if _, err := existing.Peek(1); err != nil {
					log.Fatal(err)
				}
				buffered = min(size, len(data))
			}
			underlying = existing
		case 2:
			underlying = existing // A typed nil *bufio.Reader.
		}
		before := source.calls
		render := func(r *bufio.Reader) string {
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
			return fmt.Sprintf("0 %d 0", max(16, request))
		}
		custom := observe(func() string { return render(bufio.NewReaderSize(underlying, request)) })
		def := observe(func() string { return render(bufio.NewReader(underlying)) })
		sizeReceiver := existing
		if kind == 0 {
			sizeReceiver = new(bufio.Reader)
		}
		sizeOf := observe(func() string { return fmt.Sprint(sizeReceiver.Size()) })
		wantSize := fmt.Sprint(size)
		if kind == 2 {
			wantSize = "panic"
		}
		row := fmt.Sprintf("%d %d %d %d", kind, size, buffered, request)
		got := custom + " | " + def + " | " + sizeOf
		want := constructorSpec(request) + " | " + constructorSpec(4096) + " | " + wantSize
		if got != want || source.calls != before {
			log.Fatalf("input %s: Go %q, want %q; upstream calls %d, want %d", row, got, want, source.calls, before)
		}
		fmt.Fprintln(&input, row)
		fixtures = append(fixtures, row)
		expected = append(expected, want)
	}
	for _, request := range []int{math.MinInt, -1, 0, 1, 15, 16, 17, 127, 128, 129, 4095, 4096, 4097, 8192} {
		appendCase(0, 0, request, false)
		appendCase(0, 0, request, true)
		appendCase(2, 0, request, false)
		for _, size := range []int{0, 16, 17, 128, 129, 4095, 4096, 4097, 8192} {
			for _, fill := range []bool{false, true} {
				appendCase(1, size, request, fill)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			size := 16 + random.IntN(512)
			request := size + random.IntN(33) - 16
			appendCase(random.IntN(3), size, request, random.IntN(2) == 1)
		}
	}
	for i, got := range check.LeanRows("godiff-bufio-reader-construction", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("case %d (%s): Lean %q, want %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic reader construction and size cases matched\n", len(expected))
}
