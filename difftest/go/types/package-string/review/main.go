package main

import (
	"fmt"
	"go/types"
	"log"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func panicsOnNil() (panicked bool) {
	defer func() {
		if raised := recover(); raised != nil {
			if _, ok := raised.(runtime.Error); !ok {
				panic(raised)
			}
			panicked = true
		}
	}()
	_ = (*types.Package)(nil).String()
	return false
}

func decimalBytes(value string) string {
	rows := make([]string, len(value))
	for i := range len(value) {
		rows[i] = strconv.Itoa(int(value[i]))
	}
	return strings.Join(rows, ",")
}

func main() {
	pkg := types.NewPackage("p\n\"\x80", "n\xff")
	pkg.MarkComplete()
	pkg.SetImports([]*types.Package{types.NewPackage("example/other", "other")})
	const expected = "package n\xff (\"p\\n\\\"\\x80\")"
	if got := pkg.String(); got != expected {
		log.Fatalf("Package.String = %q, want %q", got, expected)
	}
	if !panicsOnNil() {
		log.Fatal("expected runtime panic for a nil package")
	}
	const rows = "2 110 255 112 10 34 128\n-1\n"
	want := []string{decimalBytes(expected), "panic"}
	for i, got := range check.LeanRows("godiff-go-types-package-string", len(want), strings.NewReader(rows)) {
		if got != want[i] {
			log.Fatalf("package string control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed package string review controls")
}
