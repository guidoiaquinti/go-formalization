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

func run() error {
	file, err := os.CreateTemp("", "golean-runtime-print-string-")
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
		var want strings.Builder
		fmt.Fprint(&want, len(value))
		for _, b := range value {
			fmt.Fprintf(&wire, " %d", b)
			fmt.Fprintf(&want, " %d", b)
		}
		fmt.Fprintln(&wire)
		wants = append(wants, want.String())
		return enc.Encode(value)
	}
	for _, value := range []string{"", "\x00a\x00", "multi\nline\r\n\t", "日本語🙂", " leading and trailing ", "\xef\xbf\xbd\xff"} {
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
				value[i] = byte(rng.Uint64())
			}
			if err := add(value); err != nil {
				return err
			}
		}
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_RUNTIME_PRINT_STRING", file.Name()); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_RUNTIME_PRINT_STRING")
	const dir = "difftest/runtime/print-string/testdata/"
	if err := check.TestInPackage("runtime", "TestGoLeanPrintString", dir+"print_string_test.go", dir+"capture_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-runtime-print-string", len(wants), strings.NewReader(wire.String())) {
		if got != wants[i] {
			return fmt.Errorf("case %d: Lean emitted %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d raw byte sequences.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
