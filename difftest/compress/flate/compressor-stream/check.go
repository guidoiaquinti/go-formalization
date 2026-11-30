package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Op, Mode, Sink, WriterError, Sticky, Capacity, Before, Size, Seed, Style int
	Want                                                                     string
}

func main() {
	var cases []fixture
	for op := range 6 {
		for mode := range 2 {
			for _, sink := range []int{0, 1, 3} {
				for _, before := range []int{0, 1, 32, 63, 128} {
					for _, n := range []int{0, 1, 3, 31, 32, 64, 256} {
						for style := range 8 {
							cases = append(cases, fixture{Op: op, Mode: mode, Sink: sink, Capacity: (n + before + style) % 189,
								Before: before, Size: n, Seed: 61 + style, Style: style})
						}
					}
				}
			}
			window := 65535
			if mode == 1 {
				window = 32768
			}
			for _, before := range []int{0, window - 2, window - 1, window} {
				for _, n := range []int{0, 1, 7} {
					for _, sticky := range []int{0, 2, 4} {
						cases = append(cases, fixture{Op: op, Mode: mode, Capacity: window, Before: before,
							Size: n, Sticky: sticky, Style: before % 4, Seed: 64, Sink: n % 4})
					}
				}
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			c := fixture{Op: i % 6, Mode: r.Intn(2), Sink: r.Intn(4), Capacity: r.Intn(100),
				Before: r.Intn(80), Size: r.Intn(150), Seed: r.Intn(256), Style: r.Intn(16)}
			if i%11 == 0 {
				c.Sticky = 2
			}
			if i%13 == 0 {
				c.WriterError = 2
			}
			if i%29 == 0 {
				c.Sticky = 4
			}
			cases = append(cases, c)
		}
	}
	var in bytes.Buffer
	for _, c := range cases {
		fmt.Fprintln(&in, c.Op, c.Mode, c.Sink, c.WriterError, c.Sticky, c.Capacity, c.Before, c.Size, c.Seed, c.Style)
	}
	for i, row := range check.LeanRows("godiff-flate-compressor-stream", len(cases), &in) {
		cases[i].Want = row
	}
	f, err := os.CreateTemp("", "flate-compressor-stream-*.gob")
	must(err)
	defer os.Remove(f.Name())
	must(gob.NewEncoder(f).Encode(cases))
	must(f.Close())
	must(os.Setenv("GOLEAN_FLATE_COMPRESSOR_STREAM", f.Name()))
	must(check.TestInPackage("compress/flate", "TestGoLeanCompressorStream",
		"difftest/compress/flate/compressor-stream/testdata/stream_test.go",
		"difftest/compress/flate/block-writer/testdata/block_writer_test.go"))
	fmt.Printf("%d compressor stream observations, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
