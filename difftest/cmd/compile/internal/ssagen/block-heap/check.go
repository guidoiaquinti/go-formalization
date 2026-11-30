package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	I, J, Extra, Spare int
	Depth              [4]int32
	Values             []int
	Want               string
}

func expected(c fixture) string {
	render := func(a []int) string {
		v := make([]string, len(a))
		for i, x := range a {
			v[i] = strconv.Itoa(x)
		}
		return strings.Join(v, ",")
	}
	n := len(c.Values)
	less, swapped, popped := "-", "-", "-"
	if n > 0 {
		a, b := c.Values[c.I], c.Values[c.J]
		less = strconv.FormatBool(c.Depth[a%4] > c.Depth[b%4])
		swappedView := slices.Clone(c.Values)
		swappedView[c.I], swappedView[c.J] = b, a
		swapped = render(swappedView)
		popped = fmt.Sprintf("%d:%s", c.Values[n-1], render(c.Values[:n-1]))
	}
	return fmt.Sprintf("%d|%s|%s|%s:%t|%s", n, less, swapped, render(append(slices.Clone(c.Values), c.Extra)), c.Spare > 0, popped)
}

func main() {
	f, err := os.CreateTemp("", "golean-block-heap-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, r := range rows {
			fmt.Fprint(&input, r.I, " ", r.J, " ", r.Extra, " ", r.Spare)
			for _, d := range r.Depth {
				fmt.Fprint(&input, " ", d)
			}
			for _, v := range r.Values {
				fmt.Fprint(&input, " ", v)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-compiler-block-heap", len(rows), &input) {
			r := rows[i]
			r.Want = expected(r)
			if r.Want != got {
				log.Fatalf("row %+v: Lean %q", r, got)
			}
			must(enc.Encode(r))
		}
		fmt.Printf("block heap %s: %d rows\n", label, len(rows))
	}
	var fixed []fixture
	for _, depth := range [][4]int32{{0, 1, 2, 3}, {3, 2, 1, 0}, {0, 0, 0, 0}, {math.MinInt32, math.MaxInt32, 0, -1}} {
		for _, values := range [][]int{nil, {0}, {1, 0}, {0, 4, 2, 5}, {7, 4, 1, 5, 2}} {
			for i := range max(1, len(values)) {
				for j := range max(1, len(values)) {
					for spare := range 3 {
						fixed = append(fixed, fixture{i, j, 6, spare, depth, values, ""})
					}
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				var depth [4]int32
				for j := range depth {
					depth[j] = int32(rng.Uint32())
				}
				values := make([]int, rng.Intn(13))
				for j := range values {
					values[j] = rng.Intn(8)
				}
				rows[i] = fixture{rng.Intn(max(1, len(values))), rng.Intn(max(1, len(values))), rng.Intn(8), rng.Intn(5), depth, values, ""}
			}
			compare(fmt.Sprintf("%d/%d", seed, block), rows)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_BLOCK_HEAP", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/ssagen", "TestGoLeanBlockHeap", "difftest/cmd/compile/internal/ssagen/block-heap/testdata/heap_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
