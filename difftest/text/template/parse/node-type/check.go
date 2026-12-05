package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"text/template/parse"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	inputs := []int{math.MinInt, math.MinInt + 1, math.MaxInt - 1, math.MaxInt}
	for value := -128; value <= 127; value++ {
		inputs = append(inputs, value)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			inputs = append(inputs, int(random.Uint64()))
		}
	}

	var input bytes.Buffer
	for _, value := range inputs {
		fmt.Fprintln(&input, value)
	}
	rows := check.LeanRows("godiff-text-template-parse-node-type", len(inputs), &input)
	for i, value := range inputs {
		got := parse.NodeType(value).Type()
		position := parse.Pos(value).Position()
		if int(got) != value || int(position) != value || rows[i] != fmt.Sprintf("%d %d", value, value) {
			log.Fatalf("input %d: Go returned type %d and position %d, Lean returned %q", value, got, position, rows[i])
		}
	}
	fmt.Printf("Go and Lean preserved NodeType and Pos on %d signed inputs\n", len(inputs))
}
