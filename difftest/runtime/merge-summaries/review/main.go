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
	Shift uint64
	Words []uint64
	Want  string
}

func main() {
	const full4 = 17592194433028
	const half = 4611688217451692032
	const sentinel = 9223372036854775808
	cases := []struct {
		fixture
		altered string
	}{
		{fixture{2, []uint64{13194145824768, 4194306}, "10485760"}, "6291456"},
		{fixture{2, []uint64{full4, full4, 8796097216513}, "8796111896585"}, "8796111896584"},
		{fixture{2, []uint64{8796097216512, full4, full4}, "43980486082560"}, "17592207015936"},
		{fixture{2, []uint64{full4, 0, full4}, "17592194433028"}, "35184388866056"},
		{fixture{20, []uint64{half, half}, "9223372036854775808"}, "0"},
		{fixture{64, []uint64{0, 4194307}, "6291459"}, "6291456"},
		{fixture{0, []uint64{0, 4194307}, "6291456"}, "6291459"},
		{fixture{3, []uint64{sentinel + 123}, "9223372036854775808"}, "9223372036854775931"},
		{fixture{0, nil, "fatal"}, "0"},
	}
	f, err := os.CreateTemp("", "go-lean-merge-summary-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		fmt.Fprint(&input, c.Shift)
		for _, w := range c.Words {
			fmt.Fprint(&input, " ", w)
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c.fixture))
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-runtime-merge-summaries", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want || got == cases[i].altered {
			log.Fatalf("row %d: Lean %q, literal %q, altered %q", i, got, cases[i].Want, cases[i].altered)
		}
	}
	must(os.Setenv("GOLEAN_RUNTIME_MERGE_REVIEW", f.Name()))
	const dir = "difftest/runtime/merge-summaries/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanMergeSummariesReview", dir+"export_test.go", dir+"merge_test.go", dir+"merge_review_test.go"))
	fmt.Printf("passed %d literal merges and rejected %d altered results\n", len(cases), len(cases))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
