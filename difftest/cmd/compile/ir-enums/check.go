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
	Op, Class, Verb, Plus int
	Want                  string
}

func main() {
	f, err := os.CreateTemp("", "golean-ir-enums-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	compare := func(rows []fixture) {
		var input bytes.Buffer
		for _, r := range rows {
			fmt.Fprintln(&input, r.Op, r.Class, r.Verb, r.Plus)
		}
		for i, want := range check.LeanRows("godiff-compiler-ir-enums", len(rows), &input) {
			row := rows[i]
			row.Want = want
			must(enc.Encode(row))
		}
	}
	for plus := range 2 {
		for _, verb := range "vdsxq%λ界" {
			rows := make([]fixture, 256)
			for op := range rows {
				// Addition modulo 256 is a permutation, so each verb/flag covers every class.
				class := (op + int(verb) + plus) % 256
				rows[op] = fixture{Op: op, Class: class, Verb: int(verb), Plus: plus}
			}
			compare(rows)
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		rows := make([]fixture, 20000)
		for i := range rows {
			verb := rng.Intn(0x110000 - 0x800)
			if verb >= 0xd800 {
				verb += 0x800
			}
			rows[i] = fixture{Op: rng.Intn(256), Class: rng.Intn(256), Verb: verb, Plus: rng.Intn(2)}
		}
		compare(rows)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_IR_ENUMS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/ir", "TestGoLeanIREnums", "difftest/cmd/compile/ir-enums/testdata/enums_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
