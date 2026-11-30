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
	V    [13]uint64
	Want string
}

func main() {
	cases := []fixture{
		{[13]uint64{}, "0|1:1:1:main.go:1:1:false|false|0:0:0||0|0|false|<unknown position>|<unknown position>|0"},
		{[13]uint64{1, 1, 2, 4, 20, 8, 8, 3, 8, 4, 1, (1 << 30) + 1, 1},
			"1073741824|1:1:1:main.go:1:1:true|true|1:1:1|main.go|1|1|true|main.go:8:3|main.go:8:3|-1"},
		{[13]uint64{3, 2, 2, 4, 20, 8, 0, 3, 0, 3, 1, (1 << 30) - 1, 2},
			"1073741823|1:1:1:main.go:1:1:true|false|2:2:4|other.go|20|8|false|other.go|other.go:20:11[other.go:2:7]|0"},
		{[13]uint64{2, 1, 2, 4, 20, 8, 1, 3, 9, 3, 0, 1, 3},
			"1|1:1:1:main.go:1:1:false|false|1:2:4|other.go|20|8|true|é.go:1:3|other.go:21:7[main.go:3:7]|1"},
	}
	f, err := os.CreateTemp("", "golean-review-syntax-pos-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		for _, v := range c.V {
			fmt.Fprint(&input, v, " ")
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_POSITION_DISPLAY", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/syntax", "TestGoLeanPositionDisplay",
		"difftest/cmd/compile/internal/syntax/position-display/testdata/display_test.go"))
	var mismatches [11]int
	for i, got := range check.LeanRows("godiff-compiler-syntax-position-display", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want {
			log.Fatalf("fixture %d: got %q, want %q", i, got, cases[i].Want)
		}
		fields := strings.Split(got, "|")
		mutants := [11]string{fmt.Sprint(cases[i].V[11]), "0:1:1:main.go:1:1:false", "false", "0:0:0", "", "0", "0", "false",
			"", strings.Split(fields[9], "[")[0], "0"}
		for j, field := range fields {
			if field != mutants[j] {
				mismatches[j]++
			}
		}
	}
	if want := [11]int{1, 4, 1, 3, 3, 3, 3, 2, 4, 2, 2}; mismatches != want {
		log.Fatalf("mutation mismatches %v, want %v", mismatches, want)
	}
	fmt.Printf("%d independent pinned Go and Lean fixtures, mutation mismatches %v\n", len(cases), mismatches)
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
