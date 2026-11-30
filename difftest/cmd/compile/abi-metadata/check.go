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
	Values [12]int
	Want   string
}

func main() {
	f, err := os.CreateTemp("", "golean-abi-metadata-*")
	must(err)
	defer os.Remove(f.Name())
	out := bufio.NewWriter(f)
	enc := gob.NewEncoder(out)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, r := range rows {
			for _, v := range r.Values {
				fmt.Fprintf(&input, "%d ", v)
			}
			fmt.Fprintln(&input)
		}
		for i, want := range check.LeanRows("godiff-compiler-abi-metadata", len(rows), &input) {
			r := rows[i]
			r.Want = want
			must(enc.Encode(r))
		}
		fmt.Printf("ABI metadata %s: %d Lean rows\n", label, len(rows))
	}
	boundaries := []int{0, 1, 2, 4, 8}
	var fixed []fixture
	for i := range 9 {
		for _, width := range boundaries {
			for _, value := range []int{-65, -64, -63, -1, 0, 1, 63, 64, 65} {
				for _, which := range []int{0, 1, 2, 255} {
					fixed = append(fixed, fixture{Values: [12]int{i, 8 - i, 16, which, 8 - i, i, 8 - i, 128, 64, 4, value, width}})
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		rows := make([]fixture, 20000)
		for i := range rows {
			ints, floats := rng.Intn(33), rng.Intn(33)
			rows[i].Values = [12]int{ints, floats, 8 * rng.Intn(9), rng.Intn(256), rng.Intn(64),
				rng.Intn(ints + floats + 1), rng.Intn(ints + floats + 1),
				8 * rng.Intn(1000), 8 * rng.Intn(1000), rng.Intn(1000), rng.Intn(131073) - 65536, boundaries[rng.Intn(len(boundaries))]}
		}
		compare(fmt.Sprint(seed), rows)
	}
	must(out.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_ABI_METADATA", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/abi", "TestGoLeanABIMetadata", "difftest/cmd/compile/abi-metadata/testdata/metadata_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
