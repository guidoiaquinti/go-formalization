package main

import (
	"cmp"
	"fmt"
	"log"
	"math"
)

func main() {
	negativeZero := math.Copysign(0, -1)
	if got := cmp.Or(negativeZero, negativeZero); math.Float64bits(got) != 0 {
		log.Fatal("all-zero input must return the canonical zero, not an input's signed zero")
	}
	if got := cmp.Or([2]int{}, [2]int{0, 3}, [2]int{8, 0}); got != [2]int{0, 3} {
		log.Fatal("array case must return the first nonzero array")
	}
	nan := math.Float64frombits(0xfff8000000000035)
	if got := cmp.Or(complex(negativeZero, 0), complex(0, nan), complex(2, 1)); real(got) != 0 ||
		math.Float64bits(imag(got)) != math.Float64bits(nan) {
		log.Fatal("a complex value with a NaN component must be selected unchanged")
	}
	fmt.Println("three cmp.Or controls passed")
}
