package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"io"
	"log"
	"math"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode                      int
	Word, Search, Least, Hint uint64
	Allocated, Scavenged      [8]uint64
}
type receipt struct {
	Case   fixture
	Huge   uint64
	Result string
}

func main() {
	f, err := os.CreateTemp("", "golean-scavenge-input-*.gob")
	must(err)
	defer os.Remove(f.Name())
	results, err := os.CreateTemp("", "golean-scavenge-output-*.gob")
	must(err)
	defer os.Remove(results.Name())
	must(results.Close())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	rangeWidths := []uint64{1, 2, 4, 8, 16, 32, 64}
	fixed := []fixture{{Least: 3}, {Mode: 1, Least: 0}, {Mode: 1, Least: 3}, {Mode: 1, Least: 128}}
	for _, n := range rangeWidths {
		for _, w := range []uint64{0, 1, 2, 3, 1 << 63, math.MaxUint64, 0x5555555555555555, 0xaaaaaaaaaaaaaaaa} {
			fixed = append(fixed, fixture{Word: w, Least: n})
		}
		for _, search := range []uint64{0, 1, 63, 64, 65, 127, 128, 511} {
			for _, hint := range []uint64{0, 1, n - 1, n, n + 1, 63, 64, 65, 511, 512, math.MaxUint64} {
				fixed = append(fixed,
					fixture{Mode: 1, Search: search, Least: n, Hint: hint},
					fixture{Mode: 1, Search: search, Least: n, Hint: hint, Allocated: [8]uint64{1, 1 << 63, math.MaxUint64, 1, 1, 0, 1, 1}, Scavenged: [8]uint64{0, 0, 0, 0, 0, 0, 0, 1 << 63}})
			}
		}
	}
	for _, row := range fixed {
		must(enc.Encode(row))
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for i := range 20000 {
			r := fixture{Mode: i % 2, Word: rng.Uint64(), Search: uint64(rng.Intn(512)), Least: rangeWidths[rng.Intn(len(rangeWidths))], Hint: uint64(rng.Intn(600))}
			for j := range r.Allocated {
				switch i % 5 {
				case 0:
					r.Allocated[j], r.Scavenged[j] = rng.Uint64(), rng.Uint64()
				case 1:
					if rng.Intn(3) == 0 {
						r.Allocated[j] = math.MaxUint64
					}
				case 2:
					if rng.Intn(4) == 0 {
						r.Scavenged[j] = math.MaxUint64
					}
				case 3:
					r.Allocated[j] = 1 << rng.Intn(64)
					r.Scavenged[j] = 1 << rng.Intn(64)
				}
			}
			must(enc.Encode(r))
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_SCAVENGE_INPUT", f.Name()))
	must(os.Setenv("GOLEAN_SCAVENGE_OUTPUT", results.Name()))
	const dir = "difftest/runtime/scavenge-bitmap/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanScavengeBitmap", dir+"export_test.go", dir+"scavenge_test.go"))
	out, err := os.Open(results.Name())
	must(err)
	defer out.Close()
	dec := gob.NewDecoder(bufio.NewReader(out))
	count := 0
	for {
		var input bytes.Buffer
		expected := make([]string, 0, 2000)
		for len(expected) < cap(expected) {
			var observed receipt
			if err := dec.Decode(&observed); err == io.EOF {
				break
			} else if err != nil {
				must(err)
			}
			c := observed.Case
			if c.Mode == 0 {
				fmt.Fprintln(&input, 0, c.Word, c.Least)
			} else {
				fmt.Fprint(&input, 1, " ", c.Search, " ", c.Least, " ", c.Hint, " ", observed.Huge)
				for _, bits := range c.Allocated {
					fmt.Fprint(&input, " ", bits)
				}
				for _, bits := range c.Scavenged {
					fmt.Fprint(&input, " ", bits)
				}
				fmt.Fprintln(&input)
			}
			expected = append(expected, observed.Result)
		}
		if len(expected) == 0 {
			break
		}
		for i, got := range check.LeanRows("godiff-runtime-scavenge-bitmap", len(expected), &input) {
			if got != expected[i] {
				log.Fatalf("row %d: native %q, Lean %q", count+i, expected[i], got)
			}
		}
		count += len(expected)
	}
	if want := len(fixed) + 60000; count != want {
		log.Fatalf("native returned %d rows, want %d", count, want)
	}
	fmt.Printf("%d direct scavenge bitmap rows (%d boundary)\n", count, len(fixed))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
