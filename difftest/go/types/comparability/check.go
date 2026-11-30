package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	ID, Dynamic, MapMode, True, False int
	Want                              string
}

func main() {
	var rows []fixture
	maskBits := []int{0, 3, 9, 12, 15, 19, 22, 27}
	for id := range 28 {
		for dynamic := range 2 {
			rows = append(rows, fixture{ID: id, Dynamic: dynamic})
			for bits := range 1 << len(maskBits) {
				trues, falses := 0, 0
				for j, bit := range maskBits {
					if bits&(1<<j) != 0 {
						trues |= 1 << bit
					} else if j%2 == 0 {
						falses |= 1 << bit
					}
				}
				rows = append(rows, fixture{ID: id, Dynamic: dynamic, MapMode: 1, True: trues, False: falses})
			}
			rows = append(rows, fixture{ID: id, Dynamic: dynamic, MapMode: 1, True: 1 << id})
		}
	}
	var wire bytes.Buffer
	for _, r := range rows {
		fmt.Fprintln(&wire, r.ID, r.Dynamic, r.MapMode, r.True, r.False)
	}
	f, err := os.CreateTemp("", "golean-comparability-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	must(enc.Encode(len(rows)))
	for i, got := range check.LeanRows("godiff-go-types-comparability", len(rows), &wire) {
		rows[i].Want = got
		must(enc.Encode(rows[i]))
	}
	must(f.Close())
	must(os.Unsetenv("GOLEAN_COMPARABILITY_COUNT"))
	must(os.Setenv("GOLEAN_COMPARABILITY", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanComparability", "difftest/go/types/comparability/testdata/compare_test.go"))
	fmt.Printf("%d direct comparability rows\n", len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
