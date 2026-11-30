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
	Writer, Pool, ResetFailure int
	Data                       []byte
	Want                       string
}

func main() {
	file, err := os.CreateTemp("", "zip-flate-constructors-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			matching := 0
			if c.Pool == 2 {
				matching = 1
			}
			fmt.Fprintln(&input, c.Writer, matching, c.ResetFailure)
		}
		for i, result := range check.LeanRows("godiff-zip-flate-pool-constructors", len(rows), &input) {
			rows[i].Want = result
			must(encoder.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows\n", label, len(rows))
	}
	var fixed []fixture
	for writer := range 2 {
		for pool := range 3 {
			for failed := range 2 {
				for _, data := range [][]byte{nil, []byte{0}, []byte{0xff}, bytes.Repeat([]byte("abc"), 5000)} {
					fixed = append(fixed, fixture{writer, pool, failed, data, ""})
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				writer := i % 2
				pool := 2
				// Reused writers dominate the sample. Fresh allocation and wrong-type
				// fallback are covered exhaustively by the small finite branch matrix.
				if writer == 0 {
					pool = rng.Intn(3)
				}
				payload := make([]byte, rng.Intn(41))
				rng.Read(payload)
				rows[i] = fixture{writer, pool, rng.Intn(2), payload, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIP_FLATE_CONSTRUCTORS", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanFlatePoolConstructors", "difftest/archive/zip/flate-pool-constructors/testdata/pool_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
