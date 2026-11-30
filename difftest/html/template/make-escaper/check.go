package main

import (
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	ids := []string{"nil", "0", "1"}
	for i, got := range check.LeanRows("godiff-html-template-make-escaper", len(ids), strings.NewReader("-1\n0\n1\n")) {
		if want := ids[i] + " 0 0 0 0 0 0 nil"; got != want {
			log.Fatalf("namespace %s: Lean %q, expected %q", ids[i], got, want)
		}
	}
	if err := check.TestInPackage("html/template", "TestGoLeanMakeEscaper", "difftest/html/template/make-escaper/testdata/make_test.go"); err != nil {
		log.Fatal(err)
	}
}
