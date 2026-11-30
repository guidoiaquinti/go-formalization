package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode, Index, Stop int
	IDs               []int
	Want              string
}

func main() {
	f, err := os.CreateTemp("", "golean-type-lists-")
	must(err)
	defer os.Remove(f.Name())
	out := bufio.NewWriter(f)
	enc := gob.NewEncoder(out)
	var fixed []fixture
	for mode := range 3 {
		for _, i := range []int{-1, 0, 1, 2, 3, 4} {
			for stop := range 5 {
				for _, ids := range [][]int{nil, {0}, {1}, {1, 0}, {2, 2}, {0, 1, 2}, {3, 4, 5, 6}} {
					fixed = append(fixed, fixture{mode, i, stop, ids, ""})
				}
			}
		}
	}
	compare("fixed", fixed, enc)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				ids := make([]int, rng.Intn(10))
				for j := range ids {
					ids[j] = rng.Intn(8)
				}
				rows[i] = fixture{rng.Intn(3), rng.Intn(14) - 2, rng.Intn(12), ids, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows, enc)
		}
	}
	must(out.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_TYPE_LISTS", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanTypeLists", "difftest/go/types/type-lists/testdata/lists_test.go"))
}

func compare(label string, rows []fixture, enc *gob.Encoder) {
	var input bytes.Buffer
	for _, r := range rows {
		fmt.Fprint(&input, r.Mode, " ", r.Index, " ", r.Stop)
		for _, id := range r.IDs {
			fmt.Fprint(&input, " ", id)
		}
		fmt.Fprintln(&input)
	}
	for i, want := range check.LeanRows("godiff-go-types-type-lists", len(rows), &input) {
		r := rows[i]
		r.Want = want
		must(enc.Encode(r))
	}
	fmt.Printf("type lists %s: %d Lean rows\n", label, len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
