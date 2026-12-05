package main

import (
	"fmt"
	"log"
	"reflect"
	"slices"
)

type first int
type second int

func panicOnCreation(t reflect.Type) (got any) {
	defer func() { got = recover() }()
	_ = t.Outs()
	return nil
}

func main() {
	signature := reflect.TypeFor[func(string) (first, second, bool)]()
	sequence := signature.Outs()
	outputs := []reflect.Type{reflect.TypeFor[first](), reflect.TypeFor[second](), reflect.TypeFor[bool]()}
	var limitTwoFailures int
	for i, limit := range []int{1, 3, 2, 1} {
		var got []reflect.Type
		sequence(func(t reflect.Type) bool {
			got = append(got, t)
			return len(got) < limit
		})
		if !slices.Equal(got, outputs[:limit]) {
			log.Fatalf("traversal %d yielded %v, want %v", i+1, got, outputs[:limit])
		}
		if i >= 2 && !slices.Equal(nil, outputs[:limit]) {
			limitTwoFailures++
		}
	}
	if limitTwoFailures != 2 {
		log.Fatalf("two-traversal mutant failed %d cases, want 2", limitTwoFailures)
	}
	for range reflect.TypeFor[func(int)]().Outs() {
		log.Fatal("resultless function yielded a type")
	}
	const want = "reflect: Outs of non-func type int"
	if got := panicOnCreation(reflect.TypeFor[int]()); got != want {
		log.Fatalf("non-function panic = %v, want %q", got, want)
	}
	fmt.Println("Six Outs controls passed; a two-traversal limit failed two.")
}
