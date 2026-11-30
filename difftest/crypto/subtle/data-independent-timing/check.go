package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Supported, Start, Depth, Fault, Issue int
	Want                                  string
}

func main() {
	var cases []fixture
	for supported := range 2 {
		for start := range supported + 1 {
			for depth := 1; depth <= 6; depth++ {
				cases = append(cases, fixture{Supported: supported, Start: start, Depth: depth})
				for fault := 1; fault <= depth; fault++ {
					for issue := 1; issue <= 2; issue++ {
						cases = append(cases, fixture{Supported: supported, Start: start, Depth: depth, Fault: fault, Issue: issue})
					}
				}
			}
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprintf(&input, "%d %d %d %d %d\n", c.Supported, c.Start, c.Depth, c.Fault, c.Issue)
	}
	file, err := os.CreateTemp("", "golean-crypto-dit")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-crypto-dit", len(cases), &input) {
		c := cases[i]
		c.Want = lean
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_CRYPTO_DIT", file.Name()))
	must(check.TestInPackage("crypto/subtle", "TestGoLeanDataIndependentTiming",
		"difftest/crypto/subtle/data-independent-timing/testdata/dit_control_test.go"))
	fmt.Printf("%d bounded DIT traces agree with Lean on the available host paths\n", len(cases))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
