package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	dir, err := os.MkdirTemp("", "golean-runtime-function-name-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	fixtures := filepath.Join(dir, "vectors.json")
	actual := filepath.Join(dir, "genuine")
	file, err := os.Create(fixtures)
	if err != nil {
		return err
	}
	defer file.Close()
	enc := json.NewEncoder(file)
	var wire strings.Builder
	var wants []string
	add := func(raw, want string) error {
		fmt.Fprintln(&wire, raw)
		wants = append(wants, want)
		return enc.Encode([2]string{raw, want})
	}
	shapes := []string{"[]", "[go.shape.int]", "[go.shape.[]int]", "[go.shape.map[string][]int]", "[pair[[]byte,é.Value]]"}
	heads := []string{"", "runtime.fn", "process.日本", "pkg.(*Type"}
	tails := []string{"", ".func1", ").Method", "-fm", ".δ"}
	middle := []string{"", ".Method", ").Op", ".méthode"}
	for _, head := range heads {
		for _, tail := range tails {
			if err := add(head+tail, head+tail); err != nil {
				return err
			}
			for _, group := range shapes {
				if err := add(head+group+tail, head+"[...]"+tail); err != nil {
					return err
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			head := fmt.Sprintf("%s%d", heads[rng.IntN(len(heads))], rng.Uint32())
			tail := tails[rng.IntN(len(tails))]
			first, second := shapes[rng.IntN(len(shapes))], shapes[rng.IntN(len(shapes))]
			separator := middle[rng.IntN(len(middle))]
			var raw, want string
			switch rng.IntN(3) {
			case 0:
				raw, want = head+tail, head+tail
			case 1:
				raw, want = head+first+tail, head+"[...]"+tail
			case 2:
				raw, want = head+first+separator+second+tail, head+"[...]"+separator+"[...]"+tail
			}
			if err := add(raw, want); err != nil {
				return err
			}
		}
	}
	if err := file.Close(); err != nil {
		return err
	}
	for key, path := range map[string]string{
		"GOLEAN_RUNTIME_FUNCTION_NAMES":         fixtures,
		"GOLEAN_RUNTIME_GENUINE_FUNCTION_NAMES": actual,
	} {
		if err := os.Setenv(key, path); err != nil {
			return err
		}
		defer os.Unsetenv(key)
	}
	const test = "difftest/runtime/function-name/testdata/"
	if err := check.TestInPackage("runtime", "TestGoLeanRuntimeNameForPrint", test+"export_test.go", test+"function_name_test.go"); err != nil {
		return err
	}
	raw, err := os.ReadFile(actual)
	if err != nil {
		return err
	}
	for line := range strings.SplitSeq(strings.TrimSuffix(string(raw), "\n"), "\n") {
		name, want, ok := strings.Cut(line, "|")
		if !ok {
			return fmt.Errorf("malformed genuine fixture %q", line)
		}
		fmt.Fprintln(&wire, name)
		wants = append(wants, want)
	}
	for i, got := range check.LeanRows("godiff-runtime-function-name", len(wants), strings.NewReader(wire.String())) {
		if got != wants[i] {
			return fmt.Errorf("row %d: Lean = %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d deterministic and seeded function names.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
