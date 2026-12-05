package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"reflect"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	values := make([]uint, 0, 60518)
	for i := 0; i < 256; i++ {
		values = append(values, uint(i), ^uint(i))
	}
	sign := uint(1) << (strconv.IntSize - 1)
	values = append(values, sign-1, sign, sign+1)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			values = append(values, uint(random.Uint64()))
		}
	}
	var input strings.Builder
	for _, value := range values {
		fmt.Fprintf(&input, "%d %d\n", strconv.IntSize, value)
	}
	for i, got := range check.LeanRows("godiff-reflect-enum-string", len(values), strings.NewReader(input.String())) {
		value := values[i]
		kind := reflect.Kind(value).String()
		direction := reflect.ChanDir(value).String()
		if got != kind+" "+direction {
			return fmt.Errorf("word %#x: Lean %q, Go %q and %q", value, got, kind, direction)
		}
	}
	if reflect.Kind(^uint(0)).String() != "kind-1" || reflect.ChanDir(3).String() != "chan" {
		return fmt.Errorf("word maximum or bidirectional formatting control failed")
	}
	fmt.Printf("%d deterministic enum words matched for Kind.String and ChanDir.String (%d-bit)\n", len(values), strconv.IntSize)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
