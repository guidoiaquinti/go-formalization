package main

import (
	"fmt"
	"log"
	"math"
	"text/template/parse"
)

func mismatchCount(valueAt func(int) int) int {
	failures := 0
	for _, value := range []int{math.MinInt, -1, 0, 1, math.MaxInt} {
		if valueAt(value) != value {
			failures++
		}
	}
	return failures
}

func main() {
	position := func(value int) int { return int(parse.Pos(value).Position()) }
	nodeType := func(value int) int { return int(parse.NodeType(value).Type()) }
	if failures := mismatchCount(position); failures != 0 {
		log.Fatalf("Pos.Position: %d mismatches", failures)
	}
	if failures := mismatchCount(nodeType); failures != 0 {
		log.Fatalf("NodeType.Type: %d mismatches", failures)
	}
	if failures := mismatchCount(func(int) int { return 0 }); failures != 4 {
		log.Fatalf("constant-zero mutant: got %d mismatches, want 4", failures)
	}
	fmt.Println("Both accessors preserved five boundary values; the zero-return mutant failed four")
}
