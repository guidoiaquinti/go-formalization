package main

import (
	"fmt"
	"log"
	"reflect"
	"strings"
	"time"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type 名前 int
type Wires []<-chan time.Duration
type Box[T any] struct{ Value T }
type Pair[V, W any] struct {
	First  V
	Second W
}
type Alias = Box[time.Duration]
type leftTag = struct {
	Value int `tag:"["`
}
type rightTag = struct {
	Value int `tag:"]"`
}

func run() error {
	var input strings.Builder
	var rows []string
	add := func(typ reflect.Type, named bool, expected string) error {
		got := typ.Name()
		if got != expected {
			return fmt.Errorf("Name(%q) = %q, want %q", typ.String(), got, expected)
		}
		if named {
			input.WriteByte('1')
		} else {
			input.WriteByte('0')
		}
		for _, point := range typ.String() {
			fmt.Fprintf(&input, " %d", point)
		}
		input.WriteByte('\n')
		rows = append(rows, "|"+got)
		return nil
	}
	for _, witness := range []struct {
		typ  reflect.Type
		want string
	}{
		{reflect.TypeFor[int](), "int"}, {reflect.TypeFor[byte](), "uint8"},
		{reflect.TypeFor[rune](), "int32"}, {reflect.TypeFor[名前](), "名前"},
		{reflect.TypeFor[Wires](), "Wires"}, {reflect.TypeFor[time.Duration](), "Duration"},
		{reflect.TypeFor[Box[int]](), "Box[int]"},
		{reflect.TypeFor[Box[名前]](), "Box[main.名前]"},
		{reflect.TypeFor[Box[map[string][]time.Duration]](), "Box[map[string][]time.Duration]"},
		{reflect.TypeFor[Box[*Box[[]time.Duration]]](), "Box[*main.Box[[]time.Duration]]"},
		{reflect.TypeFor[Pair[Box[int], map[名前][2]time.Duration]](), "Pair[main.Box[int],map[main.名前][2]time.Duration]"},
		{reflect.TypeFor[Alias](), "Box[time.Duration]"},
	} {
		if err := add(witness.typ, true, witness.want); err != nil {
			return err
		}
	}
	for _, typ := range []reflect.Type{reflect.TypeFor[Box[leftTag]](), reflect.TypeFor[Box[rightTag]]()} {
		if !strings.HasPrefix(typ.String(), "main.Box[") {
			return fmt.Errorf("unexpected tagged generic display %q", typ.String())
		}
		if err := add(typ, true, typ.String()); err != nil {
			return err
		}
	}
	for _, typ := range []reflect.Type{
		reflect.TypeFor[*Box[time.Duration]](), reflect.TypeFor[[]Box[int]](),
		reflect.TypeFor[map[名前]Box[int]](), reflect.TypeFor[[1]Box[名前]](),
		reflect.TypeFor[chan Box[名前]](), reflect.TypeFor[func(Box[int]) Pair[int, int]](),
		reflect.TypeFor[struct{ Value Box[名前] }](), reflect.TypeFor[interface{ Read(Box[int]) }](),
		reflect.TypeFor[any](),
	} {
		if err := add(typ, false, ""); err != nil {
			return err
		}
	}
	for _, element := range []reflect.Type{reflect.TypeFor[Box[int]](), reflect.TypeFor[Box[leftTag]](),
		reflect.TypeFor[名前](), reflect.TypeFor[time.Duration](), reflect.TypeFor[struct{}]()} {
		for _, typ := range []reflect.Type{
			reflect.PointerTo(element), reflect.SliceOf(element), reflect.ArrayOf(3, element),
			reflect.ChanOf(reflect.RecvDir, element), reflect.MapOf(reflect.TypeFor[string](), element),
		} {
			if err := add(typ, false, ""); err != nil {
				return err
			}
		}
	}
	for i, got := range check.LeanRows("godiff-reflect-type-name", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d reflect.rtype.Name profiles.\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
