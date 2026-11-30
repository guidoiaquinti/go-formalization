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

type argument struct{ Kind, Payload, Depth, NilAt int }
type fixture struct {
	Args []argument
	Want string
}

func main() {
	var atoms []argument
	atoms = append(atoms, argument{})
	for kind := 1; kind <= 13; kind++ {
		for depth := range 4 {
			for nilAt := 0; nilAt <= depth; nilAt++ {
				n := 2
				if kind <= 8 {
					n = 8
				}
				for payload := range n {
					atoms = append(atoms, argument{kind, payload, depth, nilAt})
				}
			}
		}
	}
	cases := []fixture{{}}
	for i, arg := range atoms {
		cases = append(cases, fixture{Args: []argument{arg}},
			fixture{Args: []argument{{}, arg}}, fixture{Args: []argument{arg, {}, atoms[(i*13+7)%len(atoms)]}})
	}
	for _, first := range []argument{{}, {Kind: 1, Payload: 1}, {Kind: 2, Payload: 1}, {Kind: 9, Payload: 12}, {Kind: 10, Payload: 1},
		{Kind: 11, Payload: 13, Depth: 2}, {Kind: 12, Payload: 14, Depth: 2}, {Kind: 13, Payload: 15, Depth: 2, NilAt: 1}} {
		for _, second := range atoms {
			cases = append(cases, fixture{Args: []argument{first, second}}, fixture{Args: []argument{second, first, {}}})
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 20_000 {
			args := make([]argument, random.Intn(8))
			for i := range args {
				arg := atoms[random.Intn(len(atoms))]
				if arg.Kind == 9 || arg.Kind == 11 || arg.Kind == 12 || arg.Kind == 13 {
					arg.Payload = random.Intn(100_000)
				}
				args[i] = arg
			}
			cases = append(cases, fixture{Args: args})
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, len(c.Args))
		for _, arg := range c.Args {
			fmt.Fprintf(&input, " %d %d %d %d", arg.Kind, arg.Payload, arg.Depth, arg.NilAt)
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-html-argument-handling")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-html-template-argument-handling", len(cases), &input) {
		c := cases[i]
		c.Want = lean
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_HTML_ARGUMENT_HANDLING", file.Name()))
	must(check.TestInPackage("html/template", "TestGoLeanHTMLArguments",
		"difftest/html/template/argument-handling/testdata/argument_handling_test.go"))
	fmt.Printf("%d argument handling cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
