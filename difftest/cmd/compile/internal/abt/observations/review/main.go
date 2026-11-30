package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type entry struct {
	Key  int32
	Data uint8
}
type fixture struct {
	Query    int32
	Inserted []entry
	Want     string
}

func main() {
	const missing = "-2147483648:0"
	cases := []fixture{
		{0, nil, "true|false|0||0|" + strings.Repeat(missing+"|", 5) + missing},
		{3, []entry{{3, 5}}, "false|true|1|3:5|5|3:5|3:5|" + missing + "|3:5|" + missing + "|3:5"},
		{0, []entry{{2147483647, 1}, {0, 3}, {-2147483647, 2}, {0, 0}},
			"false|false|3|-2147483647:2,0:0,2147483647:1|0|-2147483647:2|2147483647:1|-2147483647:2|0:0|2147483647:1|0:0"},
	}
	input := "0\n3 3 5\n0 -2147483647 2 0 0 2147483647 1\n"
	f, err := os.CreateTemp("", "golean-review-abt-observations-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	for _, c := range cases {
		must(enc.Encode(c))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_ABT_OBSERVATIONS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/abt", "TestGoLeanABTObservations",
		"difftest/cmd/compile/internal/abt/observations/testdata/observations_test.go"))
	var mismatches [11]int
	for i, got := range check.LeanRows("godiff-compiler-abt-observations", len(cases), strings.NewReader(input)) {
		if got != cases[i].Want {
			log.Fatalf("fixture %d: got %q, want %q", i, got, cases[i].Want)
		}
		fields := strings.Split(got, "|")
		mutants := [11]string{"false", "false", "0", "", "0", fields[6], fields[5], fields[8], fields[7], fields[10], fields[9]}
		for j, field := range fields {
			if field != mutants[j] {
				mismatches[j]++
			}
		}
	}
	if want := [11]int{1, 1, 2, 2, 1, 1, 1, 2, 2, 2, 2}; mismatches != want {
		log.Fatalf("mutation mismatches %v, want %v", mismatches, want)
	}
	fmt.Printf("%d independent pinned Go and Lean fixtures, mutation mismatches %v\n", len(cases), mismatches)
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
