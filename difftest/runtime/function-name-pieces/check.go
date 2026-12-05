package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Name string
	Want [5]string
}

func run() error {
	file, err := os.CreateTemp("", "golean-runtime-name-pieces-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()

	enc := json.NewEncoder(file)
	var wire strings.Builder
	var wants []string
	add := func(f fixture) error {
		fmt.Fprintln(&wire, f.Name)
		wants = append(wants, strings.Join(f.Want[:], "|"))
		return enc.Encode(f)
	}
	shapes := []string{"[]", "[go.shape.int]", "[go.shape.[]int]", "[T[Pair[€],map[string][]int]]"}
	heads := []string{"", "runtime.fn", "process.日本", "pkg.(*Type"}
	tails := []string{"", ".func1", ").Method", "-fm", ".δ"}
	middles := []string{"", ".Method", ").Op", ".méthode"}
	for _, head := range heads {
		for _, tail := range tails {
			if err := add(fixture{head + tail, [5]string{head + tail}}); err != nil {
				return err
			}
			for _, group := range shapes {
				if err := add(fixture{head + group + tail, [5]string{head, "[...]", tail}}); err != nil {
					return err
				}
			}
			for _, middle := range middles {
				if err := add(fixture{head + shapes[3] + middle + shapes[2] + tail, [5]string{head, "[...]", middle, "[...]", tail}}); err != nil {
					return err
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			head := heads[rng.IntN(len(heads))] + strconv.FormatUint(uint64(rng.Uint32()), 10)
			tail := tails[rng.IntN(len(tails))]
			middle := middles[rng.IntN(len(middles))]
			first, second := shapes[rng.IntN(len(shapes))], shapes[rng.IntN(len(shapes))]
			var f fixture
			switch rng.IntN(3) {
			case 0:
				f = fixture{head + tail, [5]string{head + tail}}
			case 1:
				f = fixture{head + first + tail, [5]string{head, "[...]", tail}}
			case 2:
				f = fixture{head + first + middle + second + tail, [5]string{head, "[...]", middle, "[...]", tail}}
			}
			if err := add(f); err != nil {
				return err
			}
		}
	}

	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_RUNTIME_NAME_PIECES", file.Name()); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_RUNTIME_NAME_PIECES")
	const test = "difftest/runtime/function-name-pieces/testdata/function_name_pieces_test.go"
	if err := check.TestInPackage("runtime", "TestGoLeanNamePieces", test); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-runtime-function-name-pieces", len(wants), strings.NewReader(wire.String())) {
		if got != wants[i] {
			return fmt.Errorf("case %d: Lean = %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d deterministic and seeded five-piece function names.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
