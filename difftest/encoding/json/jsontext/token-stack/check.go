package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Operation, Index, Next, Capacity, Copies int
	Last, Fill                               uint64
	Stack                                    []uint64
	Want                                     string
}

func main() {
	var cases []fixture
	for flags := uint64(0); flags < 8; flags++ {
		for _, low := range []uint64{0, 1, 2, 3, (1 << 61) - 2, (1 << 61) - 1} {
			for _, depth := range []int{0, 1, 2} {
				for op := range 11 {
					for _, next := range []int{0, '{', '}', '[', ']', '"', 255} {
						cases = append(cases, fixture{Operation: op, Next: next, Copies: depth,
							Capacity: depth + 2, Fill: (flags^3)<<61 | 2, Last: flags<<61 | low, Index: next%5 - 1})
					}
				}
			}
		}
	}
	for _, n := range []int{1023, 1024, 1025, 9999, 10000, 10001} {
		for _, op := range []int{3, 5, 7, 8, 9, 10} {
			cases = append(cases, fixture{Operation: op, Next: ']', Copies: n, Capacity: n + 1,
				Fill: 1<<62 | 7, Last: 5, Index: n})
		}
	}
	cases = append(cases, fixture{Operation: 8, Capacity: -1}, fixture{Operation: 8, Capacity: 0})
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			c := fixture{Operation: i % 11, Last: r.Uint64(), Next: r.Intn(256)}
			if i%3 == 0 {
				c.Last = c.Last>>61<<61 | uint64(r.Intn(8))
			}
			c.Stack = make([]uint64, r.Intn(12))
			for j := range c.Stack {
				c.Stack[j] = r.Uint64()
			}
			c.Index = r.Intn(len(c.Stack)+4) - 1
			c.Capacity = len(c.Stack) + 2 + r.Intn(12)
			if i%7 == 0 {
				c.Capacity += 1020
			}
			cases = append(cases, c)
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, c.Operation, " ", c.Index, " ", c.Next, " ", c.Capacity, " ", c.Copies, " ", c.Last, " ", c.Fill)
		for _, entry := range c.Stack {
			fmt.Fprint(&input, " ", entry)
		}
		input.WriteByte('\n')
	}
	for i, row := range check.LeanRows("godiff-jsontext-token-stack", len(cases), &input) {
		cases[i].Want = row
	}
	f, err := os.CreateTemp("", "jsontext-token-stack-*.gob")
	must(err)
	defer os.Remove(f.Name())
	must(gob.NewEncoder(f).Encode(cases))
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONTEXT_TOKEN_STACK", f.Name()))
	must(check.TestInPackage("encoding/json/jsontext", "TestGoLeanTokenStack",
		"difftest/encoding/json/jsontext/token-stack/testdata/stack_test.go"))
	fmt.Printf("%d token stack cases, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
