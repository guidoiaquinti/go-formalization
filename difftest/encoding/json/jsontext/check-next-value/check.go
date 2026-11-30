package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var input bytes.Buffer
	var want []string
	for _, offset := range []int{0, 17} {
		for peek := range 3 {
			for value := range 3 {
				for suffix := range 3 {
					for last := range 2 {
						fmt.Fprintln(&input, offset, peek, value, suffix, last)
						result := "ok"
						switch {
						case peek != 0:
							result = fmt.Sprintf("peek %d", peek)
						case value != 0:
							result = fmt.Sprintf("value %d", value)
						case last == 1 && suffix != 0:
							result = fmt.Sprintf("suffix %d", suffix)
						}
						want = append(want, fmt.Sprintf("0 0 %d %s", offset, result))
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-check-next-value", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, expected %q", i, got, want[i])
		}
	}
	if err := check.TestInPackage("encoding/json/jsontext", "TestGoLeanCheckNextValue", "difftest/encoding/json/jsontext/check-next-value/testdata/check_test.go"); err != nil {
		log.Fatal(err)
	}
}
