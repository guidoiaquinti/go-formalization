package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/io/multi-writer/testdata/"
	if err := check.TestInPackage("io", "TestGoLeanMultiWriter", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	var input strings.Builder
	input.WriteString("0 0\n0 0 1\n0 1 1 2\n0 1 2 1 0\n")
	rows := []string{"writers", "writers 1", "writers 1 2", "writers 2 1 0"}
	for size, combinations := 0, 1; size <= 3; size, combinations = size+1, 8*combinations {
		for code := range combinations {
			fmt.Fprint(&input, "2 3 0 128 255")
			n, err := 3, 0
			var byteTrace, stringTrace []string
			for i, digits := 0, code; i < size; i, digits = i+1, digits/8 {
				flag := digits % 8
				count, tag := 3-(flag&1), (flag>>1)&1
				fmt.Fprintf(&input, " %d %d %d", count, tag, flag>>2)
				if err != 0 {
					continue
				}
				byteTrace = append(byteTrace, "b:0,128,255")
				method := "b:"
				if flag>>2 == 1 {
					method = "s:"
				}
				stringTrace = append(stringTrace, method+"0,128,255")
				if count != 3 || tag != 0 {
					n, err = count, tag
					if err == 0 {
						err = 2
					}
				}
			}
			input.WriteByte('\n')
			rows = append(rows, fmt.Sprintf("%d %d | %d %d | %s | %s", n, err, n, err,
				strings.Join(byteTrace, ";"), strings.Join(stringTrace, ";")))
		}
	}
	for i, got := range check.LeanRows("godiff-io-multi-writer", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, rows[i])
		}
	}
	fmt.Println("4 MultiWriter constructors and 585 cases per write method matched in Go and Lean")
}
