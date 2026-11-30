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
	Kind                 uint
	AllowInvalid, Quoted bool
	Want                 string
}

func main() {
	f, err := os.CreateTemp("", "go-lean-jsonv2-kinds-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	bit := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	compare := func(label string, rows []row) {
		var wire bytes.Buffer
		for _, r := range rows {
			fmt.Fprintln(&wire, r.Kind, bit(r.AllowInvalid), bit(r.Quoted))
		}
		for i, got := range check.LeanRows("godiff-jsonv2-kinds", len(rows), &wire) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d JSON kind cases\n", label, len(rows))
	}
	var fixed []row
	for kind := range uint(64) {
		for _, allow := range []bool{false, true} {
			for _, quoted := range []bool{false, true} {
				fixed = append(fixed, row{Kind: kind, AllowInvalid: allow, Quoted: quoted})
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]row, 5000)
			for i := range rows {
				kind := uint(rng.Uint64())
				if i%3 == 0 {
					kind = uint(rng.Intn(32))
				}
				rows[i] = row{Kind: kind, AllowInvalid: rng.Intn(2) == 1, Quoted: rng.Intn(2) == 1}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONV2_KINDS", f.Name()))
	must(check.TestInPackage("encoding/json/v2", "TestGoLeanKinds", "difftest/encoding/json/v2/kinds/testdata/kinds_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
