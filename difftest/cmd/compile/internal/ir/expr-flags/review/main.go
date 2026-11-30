package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/cmd/compile/internal/ir/expr-flags/testdata/flags_test.go"
	if err := check.TestInPackage("cmd/compile/internal/ir", "TestGoLeanExpressionFlags", fixture); err != nil {
		log.Fatal(err)
	}

	var failures [5][4]int
	var markFailures [2]int
	for i, row := range check.LeanRows("godiff-compiler-ir-expr-flags", 512, nil) {
		word, value := i/2, i%2
		fields := strings.Fields(row)
		if len(fields) != 6 {
			log.Fatalf("row %d: got %d fields, want 6", i, len(fields))
		}
		for bit := range 5 {
			mask := 1 << bit
			set := value * mask
			current := word & mask
			actual := fmt.Sprintf("%t:%d", current != 0, word-current+set)
			if fields[bit] != actual {
				log.Fatalf("row %d bit %d: got %q, want %q", i, bit, fields[bit], actual)
			}

			other := 1 << (bit + 1)
			if (word&other != 0) != (current != 0) {
				failures[bit][0]++
			}
			after := word - current + set
			for mutant, wrong := range []int{word - word&other + value*other, word | set, set} {
				if after != wrong {
					failures[bit][mutant+1]++
				}
			}
		}
		mark, err := strconv.Atoi(fields[5])
		if err != nil || mark != word|1 {
			log.Fatalf("row %d: MarkNonNil got %q, want %d", i, fields[5], word|1)
		}
		if mark != word^1 {
			markFailures[0]++
		}
		if mark != 1 {
			markFailures[1]++
		}
	}
	for bit, got := range failures {
		if want := [4]int{256, 384, 128, 508}; got != want {
			log.Fatalf("bit %d mutant failures %v, want %v", bit, got, want)
		}
	}
	if want := [2]int{256, 508}; markFailures != want {
		log.Fatalf("mark mutant failures %v, want %v", markFailures, want)
	}
	fmt.Printf("Expression flag controls rejected neighbor getter, neighbor setter, set-only and overwrite mutations per bit: %v. Mark mutations: %v.\n", failures[0], markFailures)
}
