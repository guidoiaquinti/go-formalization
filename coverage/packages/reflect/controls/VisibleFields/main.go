package main

import (
	"fmt"
	"log"
	"reflect"
	"slices"
)

type left struct {
	Common int
	L      int
}

type right struct {
	Common int
	R      int
}

type cycle struct {
	*cycle
	Local int
}

type field struct {
	name string
	path []int
	tag  string
}

func check[T any](want []field) {
	typ := reflect.TypeFor[T]()
	got := reflect.VisibleFields(typ)
	if len(got) != len(want) {
		log.Fatalf("%v: got %d fields, want %d", typ, len(got), len(want))
	}
	for i, expected := range want {
		actual := got[i]
		if actual.Name != expected.name || !slices.Equal(actual.Index, expected.path) || string(actual.Tag) != expected.tag {
			log.Fatalf("%v: field %d = %s %v %q, want %+v", typ, i, actual.Name, actual.Index, actual.Tag, expected)
		}
	}
}

func main() {
	check[struct {
		*left
		right
	}]([]field{{"left", []int{0}, ""}, {"L", []int{0, 1}, ""},
		{"right", []int{1}, ""}, {"R", []int{1, 1}, ""}})
	check[struct {
		*left
		right
		Common int `json:"direct"`
	}]([]field{{"left", []int{0}, ""}, {"L", []int{0, 1}, ""},
		{"right", []int{1}, ""}, {"R", []int{1, 1}, ""},
		{"Common", []int{2}, `json:"direct"`}})
	check[cycle]([]field{{"cycle", []int{0}, ""}, {"Local", []int{1}, ""}})
	fmt.Println("VisibleFields controls passed for equal-depth ambiguity, a shallow override, and a recursive pointer embed.")
}
