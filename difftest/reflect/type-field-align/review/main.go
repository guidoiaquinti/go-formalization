package main

import (
	"fmt"
	"log"
	"reflect"
	"strings"
	"sync/atomic"
	"unsafe"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type word uint32

func checkFieldOffset[T any]() {
	var holder struct {
		prefix byte
		field  T
	}
	typ := reflect.TypeFor[T]()
	if got, want := typ.FieldAlign(), int(unsafe.Offsetof(holder.field)); got != want {
		log.Fatalf("Go FieldAlign(%v) = %d, want compiler field offset %d", typ, got, want)
	}
}

func main() {
	checkFieldOffset[byte]()
	checkFieldOffset[word]()
	checkFieldOffset[[0]atomic.Uint64]()
	checkFieldOffset[struct{ Ptr *int }]()
	const input = "8 4\n1 4\n4 8\n8 8\n"
	want := []string{"4", "4", "8", "8"}
	for i, got := range check.LeanRows("godiff-reflect-type-field-align", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("Lean alignment row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed four field-alignment controls each.")
}
