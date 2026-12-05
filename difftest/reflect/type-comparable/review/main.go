package main

import (
	"fmt"
	"log"
	"reflect"
)

func main() {
	cases := []struct {
		typ  reflect.Type
		want bool
	}{
		{reflect.TypeFor[int](), true},
		{reflect.TypeFor[any](), true},
		{reflect.TypeFor[struct{}](), true},
		{reflect.TypeFor[[0][]int](), false},
		{reflect.TypeFor[struct{ Value map[int]int }](), false},
	}
	var disagreements int
	for _, c := range cases {
		got := c.typ.Comparable()
		if got != c.want {
			log.Fatalf("%v comparability = %t, want %t", c.typ, got, c.want)
		}
		if (got && c.typ.Kind() != reflect.Int) != c.want {
			disagreements++
		}
	}
	if disagreements != 1 {
		log.Fatalf("excluding Int failed %d cases, want 1", disagreements)
	}
	fmt.Println("Five comparability controls passed; excluding Int failed one.")
}
