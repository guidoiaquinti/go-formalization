package main

import (
	"fmt"
	"log"
	"math"
	"reflect"
)

func checkConversion() {
	sliceType := reflect.TypeFor[[]byte]()
	nilSlice := reflect.ValueOf([]byte(nil)).Convert(sliceType)
	emptySlice := reflect.ValueOf([]byte{}).Convert(sliceType)
	if !nilSlice.IsNil() || emptySlice.IsNil() {
		log.Fatal("slice conversion lost nil versus nonnil empty representation")
	}
	lengthOnlyFailures := 0
	for _, v := range []reflect.Value{nilSlice, emptySlice} {
		if (v.Len() == 0) != v.IsNil() {
			lengthOnlyFailures++
		}
	}

	type octet uint8
	src := []byte{7, 11, 13}
	copyValue := reflect.ValueOf(src).Convert(reflect.TypeFor[[2]byte]())
	aliasValue := reflect.ValueOf(src).Convert(reflect.TypeFor[*[2]byte]())
	narrow := reflect.ValueOf(257).Convert(reflect.TypeFor[octet]())
	if copyValue.CanAddr() || aliasValue.CanAddr() ||
		copyValue.Type() != reflect.TypeFor[[2]byte]() || aliasValue.Type() != reflect.TypeFor[*[2]byte]() ||
		narrow.Type() != reflect.TypeFor[octet]() || narrow.Uint() != 1 {
		log.Fatal("conversion changed target identity, addressability, or narrow payload")
	}
	src[0] = 17
	if copyValue.Index(0).Uint() != 7 || aliasValue.Elem().Index(0).Uint() != 17 {
		log.Fatal("slice conversion lost copy or alias behavior")
	}
	if lengthOnlyFailures != 1 {
		log.Fatalf("empty-is-nil mutant failed %d cases, want 1", lengthOnlyFailures)
	}
	fmt.Println("Five conversion controls passed. Treating every empty slice as nil failed one case.")
}

func checkZero() {
	type nested struct {
		Slices [2][]byte
		Slot   any
	}
	cases := []struct {
		v    any
		want bool
	}{
		{nested{}, true},
		{nested{Slices: [2][]byte{nil, {}}}, false},
		{nested{Slot: (*int)(nil)}, false},
		{math.Copysign(0, -1), true},
		{math.NaN(), false},
	}
	shallowFailures := 0
	for i, c := range cases {
		value := reflect.ValueOf(c.v)
		if got := value.IsZero(); got != c.want {
			log.Fatalf("zero case %d: Go returned %t, want %t", i, got, c.want)
		}
		if value.Kind() == reflect.Struct && !c.want {
			shallowFailures++
		}
	}
	if shallowFailures != 2 {
		log.Fatalf("treating every modeled aggregate as zero failed %d cases, want 2", shallowFailures)
	}
	fmt.Println("Five zero controls passed. Treating every modeled aggregate as zero failed two cases.")
}

func main() {
	checkConversion()
	checkZero()
}
