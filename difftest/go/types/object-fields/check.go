package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Live, Parent, Pos, Pkg, Type, ScopePos, NextParent, NextType, NextPos int
	Order, NextOrder                                                      uint32
	Name                                                                  []byte
	Want                                                                  string
}

func main() {
	f, err := os.CreateTemp("", "golean-object-field-")
	must(err)
	defer os.Remove(f.Name())
	out := bufio.NewWriter(f)
	enc := json.NewEncoder(out)
	var fixed []fixture
	signed := []int{math.MinInt, -1, 0, 1, math.MaxInt}
	orders := []uint32{0, 1, math.MaxUint32}
	for live := range 2 {
		for parent := range 3 {
			for typ := range 4 {
				for k, d := range orders {
					for l, next := range orders {
						for i, p := range signed {
							fixed = append(fixed, fixture{live, parent, p, (parent + i) % 3, typ, signed[(i+1)%5], (parent + 1) % 3,
								(typ + 1) % 4, signed[(i+2)%5], d, next, []byte{255, 0, byte(k + l)}, ""})
						}
					}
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
				name := make([]byte, rng.Intn(25))
				rng.Read(name)
				next := rng.Uint32()
				if i%7 == 0 {
					next = 0
				}
				rows[i] = fixture{rng.Intn(2), rng.Intn(3), int(rng.Uint64()), rng.Intn(3), rng.Intn(4), int(rng.Uint64()),
					rng.Intn(3), rng.Intn(4), int(rng.Uint64()), rng.Uint32(), next, name, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows, enc)
		}
	}
	must(out.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_TYPES_OBJECT_FIELDS", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanObjectFields", "difftest/go/types/object-fields/testdata/fields_test.go"))
}

func compare(label string, rows []fixture, enc *json.Encoder) {
	var input bytes.Buffer
	for _, r := range rows {
		fmt.Fprint(&input, r.Live, " ", r.Parent, " ", r.Pos, " ", r.Pkg, " ", r.Type, " ", r.Order, " ", r.ScopePos,
			" ", r.NextParent, " ", r.NextType, " ", r.NextOrder, " ", r.NextPos)
		for _, b := range r.Name {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	for i, want := range check.LeanRows("godiff-go-types-object-fields", len(rows), &input) {
		r := rows[i]
		r.Want = want
		must(enc.Encode(r))
	}
	fmt.Printf("Go object fields %s: %d Lean rows\n", label, len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
