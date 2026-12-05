package main

import (
	"fmt"
	"log"
	"maps"
	"math"
)

func expect(name string, got, want, mutant bool) {
	if got != want || mutant == want {
		log.Fatalf("%s: Go=%t mutant=%t want=%t", name, got, mutant, want)
	}
}

func main() {
	left, right := map[int]int{1: 0}, map[int]int{2: 0}
	expect("missing zero-value key", maps.Equal(left, right), false, left[1] == right[1])
	nan := math.NaN()
	keys := map[float64]int{nan: 7}
	values := map[int]float64{1: nan}
	expect("nonreflexive key", maps.Equal(keys, keys), false, true)
	expect("nonreflexive value", maps.Equal(values, values), false, true)
	expect("nil and empty", maps.Equal(map[int]int(nil), map[int]int{}), true, false)

	calls := 0
	compare := func(a int, b []int) bool {
		calls++
		return a+1 == len(b)
	}
	leftValue, rightValue := map[int]int{1: 2}, map[int][]int{1: {0, 0, 0}}
	expect("argument order", maps.EqualFunc(leftValue, rightValue, compare), true,
		len(rightValue[1])+1 == leftValue[1])
	if calls != 1 {
		log.Fatalf("matched key invoked the comparator %d times", calls)
	}
	if maps.EqualFunc(leftValue, map[int][]int{2: {}}, nil) ||
		maps.EqualFunc(leftValue, map[int][]int{}, nil) {
		log.Fatal("missing keys and unequal lengths must return false without a callback")
	}
	calls = 0
	if maps.EqualFunc(leftValue, rightValue, func(int, []int) bool { calls++; return false }) || calls != 1 {
		log.Fatalf("false callback must reject after one call, got %d calls", calls)
	}
	fmt.Println("map equality controls passed")
}
