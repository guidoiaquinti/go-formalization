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
	for entry, receivers := range []int{3, 3, 1} {
		for receiver := range receivers {
			var visit func([]int)
			visit = func(files []int) {
				fmt.Fprint(&input, entry, " ", receiver)
				for _, file := range files {
					fmt.Fprint(&input, " ", file)
				}
				fmt.Fprintln(&input)
				result, writes := "ok a", ""
				switch {
				case receiver == 2:
					result = "executed"
				case len(files) == 0:
					result = "empty"
				default:
					for _, file := range files {
						if file >= 2 {
							result = []string{"parse", "read"}[file-2]
							break
						}
						writes += []string{"aA", "aB"}[file]
					}
				}
				want = append(want, result+"|"+writes)
				if len(files) < 3 {
					for file := range 4 {
						visit(append(files, file))
					}
				}
			}
			visit(nil)
		}
		fmt.Fprintln(&input, entry, "0 4 0")
		want = append(want, "ok b|bBaA")
	}
	for i, got := range check.LeanRows("godiff-html-template-parse-files", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i+1, got, want[i])
		}
	}
	if err := check.TestInPackage("html/template", "TestGoLeanParseFiles",
		"difftest/html/template/parse-files/testdata/files_test.go"); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d parseFiles cases passed\n", len(want))
}
