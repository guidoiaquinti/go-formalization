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

type row struct {
	Kind       int
	Legacy     bool
	What, Want string
}

func main() {
	f, err := os.CreateTemp("", "go-lean-jsonv2-errors-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []row) {
		var wire bytes.Buffer
		for _, r := range rows {
			legacy := 0
			if r.Legacy {
				legacy = 1
			}
			fmt.Fprint(&wire, r.Kind, " ", legacy)
			for _, b := range []byte(r.What) {
				fmt.Fprint(&wire, " ", b)
			}
			fmt.Fprintln(&wire)
		}
		for i, got := range check.LeanRows("godiff-jsonv2-error-classes", len(rows), &wire) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d JSON error cases\n", label, len(rows))
	}
	var fixed []row
	for _, legacy := range []bool{false, true} {
		for kind := range 15 {
			for _, what := range []string{"", "MarshalJSON", "\xff\x00", "errors.ErrUnsupported", "\u2028", "marshaler %w"} {
				fixed = append(fixed, row{Kind: kind, Legacy: legacy, What: what})
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]row, 5000)
			for i := range rows {
				what := make([]byte, rng.Intn(24))
				rng.Read(what)
				rows[i] = row{Kind: rng.Intn(15), Legacy: rng.Intn(2) == 1, What: string(what)}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONV2_ERRORS", f.Name()))
	must(os.Unsetenv("GOLEAN_JSONV2_ERRORS_COUNT"))
	must(check.TestInPackage("encoding/json/v2", "TestGoLeanErrorClasses", "difftest/encoding/json/v2/error-classes/testdata/error_classes_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
