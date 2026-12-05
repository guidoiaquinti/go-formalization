package main

import (
	"fmt"
	"log"
	"reflect"
)

func main() {
	type namedInt int
	mutable := 7
	list := []int{9}
	cases := []struct {
		input any
		typ   reflect.Type
		nil   bool
	}{
		{nil, nil, false},
		{(*int)(nil), reflect.TypeFor[*int](), true},
		{namedInt(5), reflect.TypeFor[namedInt](), false},
		{&mutable, reflect.TypeFor[*int](), false},
		{list, reflect.TypeFor[[]int](), false},
	}
	var collapsedFailures, addressableFailures int
	for i, c := range cases {
		v := reflect.ValueOf(c.input)
		valid := c.typ != nil
		if v.IsValid() != valid || v.CanAddr() || v.CanSet() {
			log.Fatalf("case %d: unexpected validity or permissions", i)
		}
		if !valid {
			continue
		}
		if v.Type() != c.typ || !v.CanInterface() {
			log.Fatalf("case %d: changed type or Interface permission", i)
		}
		switch v.Kind() {
		case reflect.Pointer, reflect.Slice:
			if v.IsNil() != c.nil {
				log.Fatalf("case %d: changed nil status", i)
			}
		}
		if (valid && !c.nil) != valid {
			collapsedFailures++
		}
		if valid != v.CanAddr() {
			addressableFailures++
		}
	}

	if got := reflect.ValueOf(namedInt(5)).Interface(); got != namedInt(5) {
		log.Fatalf("named payload changed: %T %v", got, got)
	}
	p := reflect.ValueOf(&mutable)
	s := reflect.ValueOf(list)
	mutable, list[0] = 11, 13
	if p.Interface().(*int) != &mutable || p.Elem().Int() != 11 ||
		&s.Interface().([]int)[0] != &list[0] || s.Index(0).Int() != 13 {
		log.Fatal("ValueOf lost native reference identity or no longer sees updates")
	}
	if collapsedFailures != 1 || addressableFailures != 4 {
		log.Fatalf("unexpected failure counts: collapsed=%d addressable=%d", collapsedFailures, addressableFailures)
	}
	fmt.Println("Five ValueOf controls passed. Collapsing typed nil failed one case and marking nonnil Values addressable failed four.")
}
