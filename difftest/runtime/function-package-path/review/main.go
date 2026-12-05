package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	cases := []struct{ name, want string }{
		{"", "fatal bounds failure"},
		{"pkg.receiver.method", "path:112,107,103"},
		{"a.b/c.d/pkg.Receiver.Method", "path:97,46,98,47,99,46,100,47,112,107,103"},
		{"a.b/final", "path:97,46,98,47,102,105,110,97,108"},
		{"/.x", "path:47"},
	}
	var input strings.Builder
	for _, c := range cases {
		input.WriteByte('0')
		for _, b := range []byte(c.name) {
			input.WriteByte(' ')
			input.WriteString(strconv.Itoa(int(b)))
		}
		input.WriteByte('\n')
	}
	for i, got := range check.LeanRows("godiff-runtime-function-package-path", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].want {
			log.Fatalf("package path row %d = %q, want %q", i+1, got, cases[i].want)
		}
	}
	fmt.Printf("Lean passed %d package path controls.\n", len(cases))
}
