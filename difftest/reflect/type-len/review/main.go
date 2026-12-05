package main

import (
	"fmt"
	"log"
	"math"
	"reflect"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type seven [7]uint32

func actual(t reflect.Type) (out string) {
	defer func() {
		if caught := recover(); caught != nil {
			out = "!" + fmt.Sprint(caught)
		}
	}()
	return strconv.Itoa(t.Len())
}

func main() {
	witnesses := []struct {
		typ  reflect.Type
		wire string
		want string
	}{
		{reflect.TypeFor[[0]uint32](), "1 0 4", "0"},
		{reflect.TypeFor[seven](), "1 7 4", "7"},
		{reflect.TypeFor[[3][5]uint16](), "1 3 10", "3"},
		{reflect.ArrayOf(math.MaxInt, reflect.TypeFor[struct{}]()), fmt.Sprintf("1 %d 0", math.MaxInt), strconv.Itoa(math.MaxInt)},
		{reflect.TypeFor[*[3]byte](), "0 42 91 51 93 117 105 110 116 56", "!reflect: Len of non-array type *[3]uint8"},
		{reflect.TypeFor[[]uint32](), "0 91 93 117 105 110 116 51 50", "!reflect: Len of non-array type []uint32"},
	}
	var input strings.Builder
	for _, w := range witnesses {
		if got := actual(w.typ); got != w.want {
			log.Fatalf("Go Len(%v) = %q, want %q", w.typ, got, w.want)
		}
		fmt.Fprintln(&input, w.wire)
	}
	for i, got := range check.LeanRows("godiff-reflect-type-len", len(witnesses), strings.NewReader(input.String())) {
		w := witnesses[i]
		if got != w.want {
			log.Fatalf("Lean Len(%v) = %q, want %q", w.typ, got, w.want)
		}
	}
	fmt.Printf("Go and Lean passed %d array-length controls.\n", len(witnesses))
}
