package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type row struct {
	Op, Shape, Aux int
	Want           string
}

func main() {
	type outcome struct {
		row
		reject string
	}
	var rows []outcome
	for op := range 15 {
		rows = append(rows,
			outcome{row{op, 0, 2, "unreachable|nil"}, "runtime error: invalid memory address or nil pointer dereference|nil"},
			outcome{row{op, 3, 2, "unreachable|1:2:false"}, "unreachable|1:3:true"},
			outcome{row{op, 4, 1, "unreachable|1:3:true"}, "returned|1:3:true"},
		)
	}
	f, err := os.CreateTemp("", "golean-lazy-stubs-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	must(enc.Encode(len(rows)))
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r.row))
		fmt.Fprintln(&input, r.Op, r.Shape, r.Aux)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_LAZY_STUBS", f.Name()))
	must(os.Setenv("GOLEAN_LAZY_STUBS_COUNT", strconv.Itoa(len(rows))))
	must(check.TestInPackage("go/types", "TestGoLeanLazyStubs", "difftest/go/types/lazy-stubs/testdata/stubs_test.go"))
	for i, got := range check.LeanRows("godiff-go-types-lazy-stubs", len(rows), &input) {
		r := rows[i]
		if got != r.Want || got == r.reject {
			log.Fatalf("operation %d, shape %d: Lean %q, want %q, reject %q", r.Op, r.Shape, got, r.Want, r.reject)
		}
	}
	fmt.Printf("%d literal lazy-object controls rejected %d altered outcomes\n", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
