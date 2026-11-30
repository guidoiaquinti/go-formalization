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
	V    [8]int
	Want string
}

func main() {
	cases := []fixture{
		{[8]int{243, 3, 16, 3, 5, 2, 0, 1}, "0:3:sample:16:8:243|24|true|true|0:3:sample:16:8:242|0:3:sample:16:8:241|false:5:0,1,2|2|3:3|1:0:1|48|f2"},
		{[8]int{164, 2, 1, 0, 8, 0, 1, 0}, "0:2:sample:1:8:164|9|false|false|0:2:sample:1:8:165|0:2:sample:1:8:166|true:0:|-|0:0|-:2:-|-|-"},
	}
	f, err := os.CreateTemp("", "golean-review-compiler-fields-*")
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
	must(os.Setenv("GOLEAN_COMPILER_TYPE_FIELDS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/types", "TestGoLeanTypeFields",
		"difftest/cmd/compile/internal/types/field-metadata/testdata/fields_test.go"))
	var mismatches [12]int
	for i, got := range check.LeanRows("godiff-compiler-type-field-metadata", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want {
			log.Fatalf("fixture %d: got %q, want %q", i, got, cases[i].Want)
		}
		v := cases[i].V
		fields := strings.Split(got, "|")
		mutants := [12]string{"0:0::0:0:0", fmt.Sprint(v[2]), "false", "false", fields[0], fields[0],
			fmt.Sprintf("true:%d:", v[4]), "0", "0:0", "0:0:0", fmt.Sprint(v[2]), "f0"}
		for j, field := range fields {
			if field != mutants[j] {
				mismatches[j]++
			}
		}
	}
	if want := [12]int{2, 2, 1, 1, 2, 2, 2, 2, 1, 2, 2, 2}; mismatches != want {
		log.Fatalf("mutation mismatches %v, want %v", mismatches, want)
	}
	fmt.Printf("%d independent pinned Go and Lean fixtures, mutation mismatches %v\n", len(cases), mismatches)
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
