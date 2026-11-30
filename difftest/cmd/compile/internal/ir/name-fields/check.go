package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fields struct {
	Op     uint8
	Offset int64
	Flags  uint16
}
type fixture struct {
	Before, Replacement fields
	Tag                 int
	Want                string
}

func (f fields) String() string { return fmt.Sprintf("%d:%d:%d", f.Op, f.Offset, f.Flags) }

func main() {
	file, err := os.CreateTemp("", "golean-ir-name-fields-")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	compare := func(rows []fixture) {
		var input strings.Builder
		for i := range rows {
			r := &rows[i]
			a, b := r.Before, r.Replacement
			r.Want = fmt.Sprintf("%d/%s/%s/%s/%s", r.Tag, a,
				fields{b.Op, a.Offset, a.Flags},
				fields{a.Op, b.Offset, a.Flags},
				fields{a.Op, a.Offset, b.Flags})
			must(enc.Encode(*r))
			fmt.Fprintln(&input, a.Op, a.Offset, a.Flags, b.Op, b.Offset, b.Flags, r.Tag)
		}
		for i, got := range check.LeanRows("godiff-compiler-ir-name-fields", len(rows), strings.NewReader(input.String())) {
			if got != rows[i].Want {
				log.Fatalf("row %d gave %q, want %q", i, got, rows[i].Want)
			}
		}
	}
	edges := []int64{math.MinInt64, math.MinInt64 + 1, -1, 0, 1, math.MaxInt64 - 1, math.MaxInt64}
	var fixed []fixture
	for i, a := range edges {
		for j, b := range edges {
			for tag := range 3 {
				fixed = append(fixed, fixture{fields{uint8(i), a, 0xaaaa}, fields{uint8(255 - j), b, 0x5555}, tag, ""})
			}
		}
	}
	compare(fixed)
	for block, seed := range []int64{17, 2718, 65537, 104729} {
		rng := rand.New(rand.NewSource(seed))
		rows := make([]fixture, 1<<14)
		for i := range rows {
			current := uint16(block<<14 | i)
			rows[i] = fixture{
				fields{uint8(current), int64(rng.Uint64()), current},
				fields{uint8(^current), int64(rng.Uint64()), ^current},
				rng.Intn(3), "",
			}
		}
		compare(rows)
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_IR_NAME_FIELDS", file.Name()))
	must(check.TestInPackage("cmd/compile/internal/ir", "TestGoLeanNameFields", "difftest/cmd/compile/internal/ir/name-fields/testdata/fields_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
