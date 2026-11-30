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
	X, Y   int64
	B, Nil bool
	Raw    []byte
	Want   string
}

func main() {
	f, err := os.CreateTemp("", "golean-constant-value-markers-")
	must(err)
	defer os.Remove(f.Name())
	out := bufio.NewWriter(f)
	enc := gob.NewEncoder(out)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprint(&input, c.X, " ", c.Y, " ", flag(c.B), " ", flag(c.Nil))
			for _, raw := range c.Raw {
				fmt.Fprint(&input, " ", raw)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-go-constant-value-markers", len(rows), &input) {
			c := rows[i]
			c.Want = got
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d marker observations\n", label, len(rows))
	}
	var edges []fixture
	for _, x := range []int64{math.MinInt64, -1, 0, 1, math.MaxInt64} {
		for _, y := range []int64{math.MinInt64, -1, 0, 1, math.MaxInt64} {
			for b := range 2 {
				for n := range 2 {
					for _, raw := range [][]byte{nil, []byte("a"), {0, 0xff, 0xef, 0xbf, 0xbd}} {
						edges = append(edges, fixture{x, y, b == 1, n == 1, raw, ""})
					}
				}
			}
		}
	}
	compare("boundaries", edges)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				raw := make([]byte, r.Intn(24))
				_, err := r.Read(raw)
				must(err)
				rows[i] = fixture{int64(r.Uint64()), int64(r.Uint64()), r.Intn(2) == 1, r.Intn(2) == 1, raw, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(out.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_CONSTANT_MARKERS_ROWS", f.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanValueMarkers", "difftest/go/constant/value-markers/testdata/markers_test.go"))
}

func flag(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
