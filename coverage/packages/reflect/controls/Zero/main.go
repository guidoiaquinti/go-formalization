package main

import (
	"fmt"
	"log"
	"reflect"
)

func checkZero[T any]() reflect.Value {
	var want T
	typ := reflect.TypeFor[T]()
	got := reflect.Zero(typ)
	if got.Type() != typ || got.CanAddr() || got.CanSet() || !got.IsZero() {
		log.Fatalf("%v: incorrect descriptor, permissions, or zero status", typ)
	}
	if !reflect.DeepEqual(got.Interface(), want) {
		log.Fatalf("%v: got %#v, want %#v", typ, got.Interface(), want)
	}
	return got
}

func nilTypePanic() (recovered any) {
	defer func() { recovered = recover() }()
	reflect.Zero(nil)
	return
}

func main() {
	type namedInt int
	type aggregate struct {
		Small [2]*int
		Slot  any
	}
	cases := []reflect.Value{
		checkZero[namedInt](),
		checkZero[[]int](),
		checkZero[aggregate](),
		checkZero[[1025]byte](),
	}
	if got := nilTypePanic(); got != "reflect: Zero(nil)" {
		log.Fatalf("nil Type: got panic %v, want reflect: Zero(nil)", got)
	}
	var identifierFailures, addressableFailures int
	for _, v := range cases {
		mutantType := v.Type()
		if v.Kind() == reflect.Int {
			mutantType = reflect.TypeFor[int]()
		}
		if mutantType != v.Type() {
			identifierFailures++
		}
		if reflect.New(v.Type()).Elem().CanAddr() != v.CanAddr() {
			addressableFailures++
		}
	}
	if identifierFailures != 1 || addressableFailures != len(cases) {
		log.Fatalf("unexpected failure counts: type=%d addressable=%d", identifierFailures, addressableFailures)
	}
	fmt.Println("Five Zero controls passed. Erasing named type identity failed one case and returning an addressable Value failed four.")
}
