package main

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Tag, Element, Direction int
	Bound                   int64
	Want                    string
}

const arrayFlags = "false|false|true|false|false|false|false|false|false"

func main() {
	fixtures := []fixture{
		{0, 0, 1, 0, "false|false|false|false|false|false|false|false|false|-|-|-"},
		{1, 1, 1, 0, "true|false|false|false|false|false|false|false|false|1|-|-"},
		{2, 0, 1, 0, "false|true|false|false|false|false|false|false|false|-|-|-"},
		{3, 3, 1, 0, arrayFlags + "|3|0|-"},
		{3, 1, 1, math.MaxInt64, arrayFlags + "|1|9223372036854775807|-"},
		{4, 2, 1, 0, "false|false|false|true|false|false|false|false|false|2|-|1"},
		{4, 1, 2, 0, "false|false|false|true|false|false|false|false|false|1|-|2"},
		{4, 0, 3, 0, "false|false|false|true|false|false|false|false|false|0|-|3"},
		{5, 0, 1, 0, "false|false|false|false|true|false|false|false|false|-|-|-"},
		{6, 0, 1, 0, "false|false|false|false|false|true|false|false|false|0|-|-"},
		{7, 3, 1, 0, "false|false|false|false|false|false|true|false|false|3|-|-"},
		{8, 0, 1, 0, "false|false|false|false|false|false|false|true|false|-|-|-"},
		{9, 0, 1, 0, "false|false|false|false|false|false|false|false|true|-|-|-"},
	}
	f, err := os.CreateTemp("", "golean-review-composites-*")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	replay := func(rows []fixture) []string {
		var input strings.Builder
		for _, row := range rows {
			fmt.Fprintln(&input, row.Tag, row.Element, row.Bound, row.Direction)
			must(enc.Encode(row))
		}
		got := check.LeanRows("godiff-compiler-type-composite-access", len(rows), strings.NewReader(input.String()))
		for i, actual := range got {
			if actual != rows[i].Want {
				log.Fatalf("fixture %+v: Lean %q", rows[i], actual)
			}
		}
		return got
	}
	var mismatches [12]int
	for i, got := range replay(fixtures) {
		fields := strings.Split(got, "|")
		mutants := [12]string{"false", "false", "false", "false", "false", "false", "false", "false", "false",
			fields[9], fields[10], fields[11]}
		if fixtures[i].Tag == 6 {
			mutants[9] = "1"
		}
		if fixtures[i].Tag == 3 {
			mutants[10] = "0"
		}
		if fixtures[i].Tag == 4 {
			mutants[11] = "3"
		}
		for j, mutant := range mutants {
			if fields[j] != mutant {
				mismatches[j]++
			}
		}
	}
	if want := [12]int{1, 1, 2, 3, 1, 1, 1, 1, 1, 1, 1, 2}; mismatches != want {
		log.Fatalf("mutation mismatches %v, want %v", mismatches, want)
	}
	for _, seed := range []int64{59, 149, 307} {
		rng := rand.New(rand.NewSource(seed))
		for range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				e, bound := rng.Intn(4), rng.Int63()
				rows[i] = fixture{3, e, 1, bound, fmt.Sprintf("%s|%d|%d|-", arrayFlags, e, bound)}
			}
			replay(rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_TYPE_COMPOSITES", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/types", "TestGoLeanCompilerTypeComposites",
		"difftest/cmd/compile/internal/types/composite-access/testdata/composite_test.go"))
	fmt.Printf("%d literal fixtures rejected mutants %v. 60000 additional full-width array bounds matched.\n", len(fixtures), mismatches)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
