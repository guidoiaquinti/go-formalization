package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Chunk    []byte
	Slots    []uint64
	Entries  []uint64
	MaxIndex uint64
	Wide     bool
}

func canonical(entries []uint64, spare int, wide bool) fixture {
	chunk := make([]byte, binary.MaxVarintLen64)
	for _, entry := range entries {
		chunk = binary.AppendUvarint(chunk, entry)
	}
	binary.PutVarint(chunk, int64(len(chunk)))
	slots := make([]uint64, len(entries)+spare)
	for i := range slots {
		slots[i] = uint64(i + 11)
	}
	maxIndex := uint64(math.MaxInt32) + 1
	if wide {
		maxIndex = uint64(math.MaxInt64) + 1
	}
	return fixture{chunk, slots, entries, maxIndex, wide}
}

func main() {
	f, err := os.CreateTemp("", "golean-suffix-read-slice-*.gob")
	must(err)
	defer os.Remove(f.Name())
	out := bufio.NewWriter(f)
	enc := gob.NewEncoder(out)
	compare := func(label string, cases []fixture) {
		var input bytes.Buffer
		for _, c := range cases {
			must(enc.Encode(c))
			fmt.Fprint(&input, c.MaxIndex, " ", len(c.Chunk))
			for _, b := range c.Chunk {
				fmt.Fprint(&input, " ", b)
			}
			for _, slot := range c.Slots {
				fmt.Fprint(&input, " ", slot)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-suffixarray-read-slice", len(cases), &input) {
			c := cases[i]
			var want strings.Builder
			fmt.Fprint(&want, len(c.Entries))
			for _, v := range c.Entries {
				fmt.Fprint(&want, " ", v)
			}
			for _, v := range c.Slots[len(c.Entries):] {
				fmt.Fprint(&want, " ", v)
			}
			if got != want.String() {
				log.Fatalf("%s case %d: Lean got %q, want %q", label, i, got, want.String())
			}
		}
		fmt.Printf("%s: %d canonical chunks agree with Lean\n", label, len(cases))
	}
	var boundary []fixture
	for _, wide := range []bool{false, true} {
		boundary = append(boundary, canonical(nil, 2, wide))
		for v := range 128 {
			boundary = append(boundary, canonical([]uint64{uint64(v)}, 2, wide))
		}
		for shift := 7; shift < 64; shift += 7 {
			v := uint64(1) << shift
			if !wide && v > math.MaxInt32 || v > math.MaxInt64 {
				continue
			}
			boundary = append(boundary, canonical([]uint64{v - 1, v, v + 1}, 2, wide))
		}
		limit := uint64(math.MaxInt32)
		if wide {
			limit = math.MaxInt64
		}
		boundary = append(boundary, canonical([]uint64{limit}, 0, wide))
	}
	compare("boundaries", boundary)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			cases := make([]fixture, 5000)
			for i := range cases {
				wide := rng.Intn(2) == 0
				entries := make([]uint64, rng.Intn(16))
				for j := range entries {
					bits := 31
					if wide {
						bits = 63
					}
					entries[j] = rng.Uint64() >> (64 - rng.Intn(bits+1))
				}
				cases[i] = canonical(entries, rng.Intn(6), wide)
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), cases)
		}
	}
	must(out.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_SUFFIX_READ_SLICE", f.Name()))
	must(check.TestInPackage("index/suffixarray", "TestGoLeanReadSlice", "difftest/index/suffixarray/read-slice/testdata/read_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
