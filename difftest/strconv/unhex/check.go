package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const digits = "0123456789ABCDEF"
	for n, got := range check.LeanRows("godiff-strconv-unhex", 256, nil) {
		b := byte(n)
		if 'a' <= b && b <= 'f' {
			b -= 'a' - 'A'
		}
		i := strings.IndexByte(digits, b)
		want := fmt.Sprintf("%d %t", max(i, 0), i >= 0)
		if got != want {
			log.Fatalf("unhex(%#02x): Lean = %q, want %q", n, got, want)
		}
	}
	if err := check.TestInPackage("strconv", "TestGoLeanUnhex", "difftest/strconv/unhex/testdata/export_test.go", "difftest/strconv/unhex/testdata/unhex_test.go"); err != nil {
		log.Fatal(err)
	}
	fmt.Println("strconv.unhex: 256 native and Lean byte results match hexadecimal digit lookup.")
}
