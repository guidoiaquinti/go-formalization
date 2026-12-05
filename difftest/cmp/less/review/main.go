package main

import (
	"cmp"
	"fmt"
	"log"
	"math"
)

func expect[T cmp.Ordered](name string, a, b T, want bool) {
	if cmp.Less(a, b) != want {
		log.Fatalf("%s: Less(%v, %v) must be %t", name, a, b, want)
	}
}

func main() {
	nan := math.Float64frombits(0xfff8000000000037)
	otherNaN := math.Float64frombits(0x7ff0000000000001)
	negativeZero := math.Copysign(0, -1)
	expect("NaN before negative infinity", nan, math.Inf(-1), true)
	expect("negative infinity after NaN", math.Inf(-1), nan, false)
	expect("distinct NaNs unordered", nan, otherNaN, false)
	expect("signed zeros unordered", negativeZero, 0, false)
	expect("signed zeros unordered reversed", 0, negativeZero, false)
	expect("negative subnormal before zero", -math.SmallestNonzeroFloat64, 0, true)
	expect("unsigned byte order", "\x7f", "\x80", true)
	expect("prefix order with NUL suffix", "\xff", "\xff\x00", true)
	expect("signed integer equality", -42, -42, false)
	expect("largest unsigned integer after smaller integer", ^uint64(0), uint64(0), false)
	if nan < math.Inf(-1) {
		log.Fatal("ordinary less-than mutant must fail the NaN-first case")
	}
	if !(negativeZero <= 0) {
		log.Fatal("non-strict comparison mutant must fail the signed-zero case")
	}
	fmt.Println("cmp.Less: 10 controls passed, rejecting ordinary and non-strict comparison mutants")
}
