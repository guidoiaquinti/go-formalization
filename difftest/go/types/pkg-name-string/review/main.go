package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func decimalBytes(value string) string {
	bytes := make([]string, len(value))
	for i := range len(value) {
		bytes[i] = strconv.Itoa(int(value[i]))
	}
	return strings.Join(bytes, ",")
}

func main() {
	const input = "-1\n1 120 -1 1 112 1 113\n1 120 0 1 112 1 113\n1 120 1 120 1 112 1 113\n1 120 1 113 1 112 1 113\n1 120 3 97 0 255 0 1 120\n"
	want := []string{"panic", "panic", decimalBytes("package x"), decimalBytes("package x"),
		decimalBytes(`package x ("q")`), decimalBytes(`package x ("a\x00\xff")`)}
	for i, got := range check.LeanRows("godiff-go-types-pkg-name-string", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("package row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Lean passed %d package name formatting controls.\n", len(want))
}
