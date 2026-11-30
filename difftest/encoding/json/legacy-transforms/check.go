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
	Fields [10]int
	Want   string
}

func main() {
	kinds := []int{0, 'n', '"', '0', 'f', 't', '[', ']', '{', '}', 255}
	var cases []fixture
	for op := range 3 {
		for shape := range 9 {
			for tag := range 11 {
				for typ := range 7 {
					for _, kind := range kinds {
						for _, p := range []int{0, 3, 6} {
							i := op + shape + tag + typ + kind + p
							cases = append(cases, fixture{Fields: [10]int{op, shape, tag, i % 12, typ, i - 113, kind, i % 14, p, i % 4}})
						}
					}
				}
			}
		}
	}
	for typ := range 7 {
		for raw := range 14 {
			for _, kind := range kinds {
				i := typ + raw
				cases = append(cases, fixture{Fields: [10]int{3, 0, 1, i % 12, typ, i, kind, raw, 0, 0}})
			}
		}
	}
	boundary := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for range 20_000 {
			cases = append(cases, fixture{Fields: [10]int{r.Intn(3), r.Intn(9), r.Intn(11), r.Intn(12), r.Intn(7),
				int(int32(r.Uint32())), kinds[r.Intn(len(kinds))], r.Intn(14), r.Intn(8), r.Intn(4)}})
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		for i, v := range c.Fields {
			if i > 0 {
				input.WriteByte(' ')
			}
			fmt.Fprint(&input, v)
		}
		input.WriteByte('\n')
	}
	for i, row := range check.LeanRows("godiff-json-legacy-transforms", len(cases), &input) {
		cases[i].Want = row
	}
	f, err := os.CreateTemp("", "json-legacy-transforms-*.gob")
	must(err)
	defer os.Remove(f.Name())
	must(gob.NewEncoder(f).Encode(cases))
	must(f.Close())
	must(os.Setenv("GOLEAN_JSON_LEGACY_TRANSFORM", f.Name()))
	must(check.TestInPackage("encoding/json", "TestGoLeanLegacyTransforms", "difftest/encoding/json/legacy-transforms/testdata/transform_test.go"))
	fmt.Printf("%d legacy JSON transform cases, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), boundary)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
