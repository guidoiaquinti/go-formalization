package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type entry struct{ Key, Value int32 }
type fixture struct {
	Left, Right   []entry
	Sharing, Mode int
	Want          string
}

func main() {
	one := []entry{{-2, 5}}
	sorted := []entry{{-2, 1}, {3, 5}, {9, 6}}
	cases := []fixture{
		{one, one, 1, 3, "true|true:|true|true:|-2:5"},
		{one, one, 2, 3, "true|true:|true|true:|-2:5"},
		{one, []entry{{-2, 7}, {3, 9}}, 0, 3, "false|false:|false|panic:5:7|-2:5"},
		{sorted, []entry{{-2, 2}, {3, 4}, {9, 7}}, 0, 2, "false|false:1:2,5:4|false|false:1:2,5:4|-2:1; 3:5; 9:6"},
		{sorted, []entry{{-1, 2}, {3, 4}, {9, 7}}, 0, 3, "false|false:|false|false:|-2:1; 3:5; 9:6"},
		{one, one, 0, 0, "true|true:5:5|true|true:5:5|-2:5"},
	}
	f, err := os.CreateTemp("", "golean-review-abt-equality-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(c))
		same, shared := 0, 0
		if c.Sharing == 1 {
			same = 1
		}
		if c.Sharing != 0 {
			shared = 1
		}
		fmt.Fprint(&input, same, " ", shared, " ", c.Mode, " ", len(c.Left))
		for i, e := range c.Left {
			fmt.Fprint(&input, " ", e.Key, " ", e.Value, " ", i)
		}
		for i, e := range c.Right {
			fmt.Fprint(&input, " ", e.Key, " ", e.Value, " ", i+len(c.Left))
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_ABT_EQUALITY", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/abt", "TestGoLeanABTEquality", "difftest/cmd/compile/internal/abt/equality/testdata/equality_test.go"))
	var mismatches [5]int
	for i, got := range check.LeanRows("godiff-compiler-abt-equality", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want {
			log.Fatalf("fixture %d: got %q, want %q", i, got, cases[i].Want)
		}
		fields := strings.Split(got, "|")
		mutants := [5]string{"false", fields[3], "true", "false:", ""}
		for j, field := range fields {
			if field != mutants[j] {
				mismatches[j]++
			}
		}
	}
	if want := [5]int{3, 1, 3, 5, 6}; mismatches != want {
		log.Fatalf("mutation mismatches %v, want %v", mismatches, want)
	}
	fmt.Printf("%d independent pinned Go and Lean fixtures, mutation mismatches %v\n", len(cases), mismatches)
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
