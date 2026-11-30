package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	want := []string{"0 action", "30 break", "0 none", "30 continue", "27 if",
		"10 plain", "0 range", "10 template", "10 plain", "27 with", "panic"}
	var input bytes.Buffer
	for i := range want {
		fmt.Fprintln(&input, i)
	}
	for i, got := range check.LeanRows("godiff-html-template-escape-dispatch", len(want), &input) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	if err := check.TestInPackage("html/template", "TestGoLeanEscapeDispatch",
		"difftest/html/template/escape-dispatch/testdata/dispatch_test.go"); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d escape dispatch fixtures passed\n", len(want))
}
