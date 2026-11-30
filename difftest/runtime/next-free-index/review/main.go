package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	First, Limit uint16
	Cache        uint64
	Bytes        [128]uint8
	Want         string
}
type literal struct {
	fixture
	altered string
}

func main() {
	full := [128]uint8{}
	for i := range full {
		full[i] = 0xff
	}
	skip64 := full
	skip64[8] = 0xdf
	after63 := full
	after63[8] = 0xfe
	skip128 := full
	skip128[16] = 0xee
	cases := []literal{
		{fixture{4, 4, 85, full, "4 4 85"}, "4 4 0"},
		{fixture{3, 64, 0, full, "64 64 0"}, "64 3 0"},
		{fixture{60, 62, 8, full, "62 62 8"}, "62 62 0"},
		{fixture{3, 100, 0, skip64, "69 70 0"}, "69 69 32"},
		{fixture{61, 100, 4, after63, "63 64 1"}, "63 64 0"},
		{fixture{0, 64, 1 << 63, full, "63 64 0"}, "63 64 9223372036854775808"},
		{fixture{32, 200, 0, skip128, "128 129 8"}, "64 65 0"},
		{fixture{129, 134, 1 << 6, full, "134 134 64"}, "135 136 0"},
		{fixture{0, 1024, 0, full, "1024 1024 0"}, "1024 960 0"},
		{fixture{5, 3, 0, [128]uint8{}, "fatal error: s.freeindex > s.nelems"}, "3 3 0"},
	}
	f, err := os.CreateTemp("", "go-lean-next-free-index-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	must(enc.Encode(len(cases)))
	var wire strings.Builder
	for _, c := range cases {
		fmt.Fprint(&wire, c.First, " ", c.Limit, " ", c.Cache)
		for _, b := range c.Bytes {
			fmt.Fprint(&wire, " ", b)
		}
		fmt.Fprintln(&wire)
		must(enc.Encode(c.fixture))
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-runtime-next-free-index", len(cases), strings.NewReader(wire.String())) {
		if got != cases[i].Want || got == cases[i].altered {
			log.Fatalf("row %d: Lean %q, literal %q, altered %q", i, got, cases[i].Want, cases[i].altered)
		}
	}
	must(os.Setenv("GOLEAN_NEXT_FREE_REVIEW", f.Name()))
	const dir = "difftest/runtime/next-free-index/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanNextFreeIndexReview", dir+"export_test.go", dir+"index_review_test.go"))
	fmt.Printf("passed %d literal next-free receipts and rejected %d altered results\n", len(cases), len(cases))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
