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
	Key      int32
	Data     uint8
	Inserted []entry
	Want     string
}

func main() {
	const missing = "-2147483648:0"
	const exhausted = "true:" + missing + ",true:" + missing
	cases := []fixture{
		{3, 5, nil, "0/1:3:5|0:/0:/1:3:5|0/0:|" + missing + "/0:|" + missing + "/0:|" + exhausted},
		{6, 0, []entry{{6, 1}, {-2, 3}},
			"1/2:-2:3,6:0|2:-2:3,6:1/2:-2:3,6:1/2:-2:3,6:0|1/1:-2:3|-2:3/1:6:1|6:1/1:-2:3|false:-2:3,false:6:1," + exhausted},
		{0, 4, []entry{{7, 0}, {-3, 2}, {7, 1}, {1, 0}},
			"0/4:-3:2,0:4,1:0,7:1|3:-3:2,1:0,7:1/3:-3:2,1:0,7:1/4:-3:2,0:4,1:0,7:1|0/3:-3:2,1:0,7:1|-3:2/2:1:0,7:1|7:1/2:-3:2,1:0|false:-3:2,false:1:0,false:7:1," + exhausted},
	}
	const input = "3 5\n6 0 -2 3 6 1\n0 4 -3 2 1 0 7 1\n"

	f, err := os.CreateTemp("", "golean-review-abt-state-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	for _, c := range cases {
		must(enc.Encode(c))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_ABT_STATE", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/abt", "TestGoLeanABTState",
		"difftest/cmd/compile/internal/abt/state/testdata/state_test.go"))

	var mismatches [8]int
	for i, got := range check.LeanRows("godiff-compiler-abt-state", len(cases), strings.NewReader(input)) {
		if got != cases[i].Want {
			log.Fatalf("fixture %d: got %q, want %q", i, got, cases[i].Want)
		}
		fields := strings.Split(got, "|")
		copyStates := strings.Split(fields[1], "/")
		// Mutants respectively ignore insertion, drop the clone contents, ignore deletion,
		// swap extremes, create an empty cursor, fail to advance, and report done early.
		actual := [8]string{fields[0], copyStates[0], fields[2], fields[3], fields[4], fields[5], fields[5], fields[5]}
		mutants := [8]string{"0/" + copyStates[1], "0:", "0/" + copyStates[1], fields[4], fields[3], exhausted,
			withoutAdvance(fields[5]), strings.ReplaceAll(fields[5], "false:", "true:")}
		for j := range actual {
			if actual[j] != mutants[j] {
				mismatches[j]++
			}
		}
	}
	if want := [8]int{3, 2, 1, 2, 2, 2, 2, 2}; mismatches != want {
		log.Fatalf("mutation mismatches %v, want %v", mismatches, want)
	}
	fmt.Printf("%d independent pinned Go and Lean fixtures, mutation mismatches %v\n", len(cases), mismatches)
}

func withoutAdvance(trace string) string {
	if !strings.HasPrefix(trace, "false:") {
		return trace
	}
	calls := strings.Split(trace, ",")
	for i := range calls {
		calls[i] = calls[0]
	}
	return strings.Join(calls, ",")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
