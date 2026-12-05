package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct{ Value, Want []byte }

func run() error {
	file, err := os.CreateTemp("", "golean-runtime-print-indented-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()

	enc := json.NewEncoder(file)
	var wire strings.Builder
	var wants []string
	add := func(value []byte) error {
		fmt.Fprint(&wire, len(value))
		for _, b := range value {
			fmt.Fprintf(&wire, " %d", b)
		}
		fmt.Fprintln(&wire)
		want := strings.ReplaceAll(string(value), "\n", "\n\t")
		var rendered strings.Builder
		fmt.Fprint(&rendered, len(want))
		for i := range len(want) {
			fmt.Fprintf(&rendered, " %d", want[i])
		}
		wants = append(wants, rendered.String())
		return enc.Encode(fixture{value, []byte(want)})
	}
	for _, value := range []string{
		"", "\n", "\n\n", "prefix\n", "\nstart", "a\r\nb\n\tc", "\x00\xff\n\x00", "日本語\n🙂", "no newline",
	} {
		if err := add([]byte(value)); err != nil {
			return err
		}
	}

	for i := range 256 {
		if err := add([]byte{byte(i)}); err != nil {
			return err
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			value := make([]byte, rng.IntN(33))
			for i := range value {
				if rng.IntN(4) == 0 {
					value[i] = '\n'
				} else {
					value[i] = byte(rng.Uint64())
				}
			}
			if err := add(value); err != nil {
				return err
			}
		}
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_RUNTIME_PRINT_INDENTED", file.Name()); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_RUNTIME_PRINT_INDENTED")
	const dir = "difftest/runtime/print-indented/testdata/"
	if err := check.TestInPackage("runtime", "TestGoLeanPrintIndented", dir+"print_indented_test.go", dir+"capture_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-runtime-print-indented", len(wants), strings.NewReader(wire.String())) {
		if got != wants[i] {
			return fmt.Errorf("case %d: Lean emitted %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d indented byte sequences.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
