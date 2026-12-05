package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/as-go-version/review/testdata/version_control_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanAsGoVersionReview", fixture); err != nil {
		log.Fatal(err)
	}
	witnesses := []struct{ input, want string }{
		{"go1", "go1"},
		{"go2", "go2.0"},
		{"go1.0rc0", "go1"},
		{"go1.27rc2-\xff", "go1.27"},
		{"go1.27.1-custom", "go1.27"},
		{"go1.27.1rc2", ""},
		{"go01.27", ""},
		{"go1.27rc01", ""},
		{"go1.27{", ""},
		{"go1:", ""},
		{"go1.27rc:", ""},
		{"go1.27preview", "go1.27"},
		{"go999999999999999999999.0", "go999999999999999999999.0"},
	}
	var input strings.Builder
	for _, w := range witnesses {
		fmt.Fprint(&input, len(w.input))
		for i := range len(w.input) {
			fmt.Fprintf(&input, " %d", w.input[i])
		}
		fmt.Fprintln(&input)
	}
	for i, got := range check.LeanRows("godiff-go-types-as-go-version", len(witnesses), strings.NewReader(input.String())) {
		w := witnesses[i]
		if got != "lang:"+w.want {
			log.Fatalf("Lean asGoVersion(%q) = %q, want %q", w.input, got, "lang:"+w.want)
		}
	}
	fmt.Printf("Go and Lean passed %d version grammar controls.\n", len(witnesses))
}
