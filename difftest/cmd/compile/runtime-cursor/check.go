package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
	"log"
	"math"
	"math/rand"
	"os"
)

type fixture struct {
	Offset                                     int64
	Symbol, Tag, Index, Count, NewCount, Field int
	Want                                       string
}

func main() {
	f, err := os.CreateTemp("", "golean-compiler-cursor-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprintln(&input, c.Symbol, c.Offset, c.Tag, c.Index, c.Count, c.NewCount, c.Field)
		}
		for i, got := range check.LeanRows("godiff-compiler-runtime-cursor", len(rows), &input) {
			c := rows[i]
			c.Want = got
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d Lean rows recorded\n", label, len(rows))
	}
	var fixed []fixture
	for _, off := range []int64{math.MinInt64, -9, -1, 0, 1, math.MaxInt64 - 1, math.MaxInt64} {
		for s := range 3 {
			for tag := range 5 {
				for field := range 3 {
					for _, n := range []int{0, 1, 3, 7} {
						fixed = append(fixed, fixture{Offset: off, Symbol: s, Tag: tag, Index: n % 3, Count: 3, NewCount: n, Field: field})
					}
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		rows := make([]fixture, 20000)
		for i := range rows {
			count := rng.Intn(8) + 1
			rows[i] = fixture{Offset: int64(rng.Uint64()), Symbol: rng.Intn(3), Tag: rng.Intn(5), Index: rng.Intn(count), Count: count,
				NewCount: rng.Intn(13), Field: rng.Intn(3)}
		}
		compare(fmt.Sprint("seed ", seed), rows)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_CURSOR", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/rttype", "TestGoLeanRuntimeCursor", "difftest/cmd/compile/runtime-cursor/testdata/cursor_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
