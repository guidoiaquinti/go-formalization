package main

import (
	"fmt"
	"log"
	"reflect"
)

type Inner struct {
	A, B, C int
}

type Outer struct {
	Inner
	_ bool
}

func capture(t reflect.Type) (count int, panicText string) {
	defer func() {
		if p := recover(); p != nil {
			panicText = fmt.Sprint(p)
		}
	}()
	return t.NumField(), ""
}

func main() {
	outer := reflect.TypeFor[Outer]()
	var flattenDisagreements int
	for _, fixture := range []struct {
		typ  reflect.Type
		want int
	}{
		{reflect.TypeFor[struct{}](), 0},
		{reflect.TypeFor[Inner](), 3},
		{outer, 2},
	} {
		got, panicText := capture(fixture.typ)
		if got != fixture.want || panicText != "" {
			log.Fatalf("%v: got (%d, %q), want (%d, empty panic)", fixture.typ, got, panicText, fixture.want)
		}
		flattened := got
		for i := range got {
			field := fixture.typ.Field(i)
			if field.Anonymous && field.Type.Kind() == reflect.Struct {
				flattened += field.Type.NumField() - 1
			}
		}
		if flattened != fixture.want {
			flattenDisagreements++
		}
	}
	const want = "reflect: NumField of non-struct type *main.Outer"
	if _, got := capture(reflect.PointerTo(outer)); got != want {
		log.Fatalf("pointer panic = %q, want %q", got, want)
	}
	if flattenDisagreements != 1 {
		log.Fatalf("flatten mutant disagreed on %d fixtures, want 1", flattenDisagreements)
	}
	fmt.Println("Four NumField controls passed; flattening embedded fields disagreed on one fixture.")
}
