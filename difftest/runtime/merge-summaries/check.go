package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Shift  uint64
	Words  []uint64
	Oracle string
	Want   string
}

// Number of free prefix, maximum free run, and free suffix in a miniature bitmap.
func summarize(bitmap uint64, width int) uint64 {
	prefix, most, trailing := 0, 0, 0
	for i := range width {
		if bitmap&(1<<i) != 0 {
			trailing = 0
			continue
		}
		trailing++
		if trailing == i+1 {
			prefix++
		}
		most = max(most, trailing)
	}
	return uint64(prefix) | uint64(most)<<21 | uint64(trailing)<<42
}

func main() {
	f, err := os.CreateTemp("", "golean-merge-summaries-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	batch := func(rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprint(&input, c.Shift)
			for _, p := range c.Words {
				fmt.Fprint(&input, " ", p)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-runtime-merge-summaries", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
	}

	rows := []fixture{{Oracle: "fatal"}}
	for bitmap := range uint64(256) {
		a, b := summarize(bitmap&15, 4), summarize(bitmap>>4, 4)
		rows = append(rows, fixture{Shift: 2, Words: []uint64{a, b}, Oracle: fmt.Sprint(summarize(bitmap, 8))})
	}
	for _, shift := range []uint64{0, 9, 21, 63, 64, 65, math.MaxUint64} {
		for _, words := range [][]uint64{{0}, {math.MaxUint64}, {1 << 63}, {0, 1 << 63}, {1 << 63, 0}, {1 << 63, 1 << 63}} {
			rows = append(rows, fixture{Shift: shift, Words: words})
		}
	}
	batch(rows)

	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				shift := uint64(rng.Intn(70))
				words := make([]uint64, 1+rng.Intn(12))
				for n := range words {
					words[n] = rng.Uint64()
				}
				oracle := ""
				if i%2 == 0 {
					shift = uint64(rng.Intn(3))
					width := 1 << shift
					bitmap := rng.Uint64()
					for n := range words {
						words[n] = summarize((bitmap>>(n*width))&uint64((1<<width)-1), width)
					}
					oracle = fmt.Sprint(summarize(bitmap, width*len(words)))
				}
				rows[i] = fixture{Shift: shift, Words: words, Oracle: oracle}
			}
			batch(rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_MERGE_SUMMARIES", f.Name()))
	const dir = "difftest/runtime/merge-summaries/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanMergeSummaries", dir+"export_test.go", dir+"merge_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
