package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/io/multi-reader/testdata/"
	if err := check.TestInPackage("io", "TestGoLeanMultiReader", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	var input strings.Builder
	input.WriteString("0\n0 1\n0 1 2\n0 2 1 0\n1\n1\n1 0\n1 1 2 255\n")
	rows := []string{"readers", "readers 1", "readers 1 2", "readers 2 1 0", "0 true", "0 true", "0 true 0", "0 true 1 2 255"}
	for size, combinations := 0, 1; size <= 3; size, combinations = size+1, 6*combinations {
		for code := range combinations {
			fmt.Fprint(&input, 3)
			n, status, remaining, calls, active := 0, 1, 0, 0, true
			var script []string
			for i, digits := 0, code; i < size; i, digits = i+1, digits/6 {
				count, tag := digits%2, digits%6/2
				fmt.Fprintf(&input, " %d %d", count, tag)
				script = append(script, fmt.Sprintf("%d,%d", count, tag))
				if !active {
					continue
				}
				calls++
				if count == 0 && tag == 1 {
					continue
				}
				active = false
				remaining = size - i
				if tag == 1 {
					remaining--
					if remaining > 0 {
						tag = 0
					}
				}
				n, status = count, tag
			}
			input.WriteByte('\n')
			rows = append(rows, fmt.Sprintf("%d %d %d %d | %s", n, status, remaining, calls,
				strings.Join(script[size-remaining:], ";")))
		}
	}
	for i, got := range check.LeanRows("godiff-io-multi-reader", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, rows[i])
		}
	}
	fmt.Println("4 constructor and 4 EOF sentinel profiles, and 259 read scripts matched; Go ran both flat and nested scripts")
}
