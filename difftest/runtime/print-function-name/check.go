package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Name string
	Want string
}

func run() error {
	file, err := os.CreateTemp("", "golean-runtime-print-function-name-")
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
		wants = append(wants, f.Want)
		return enc.Encode(f)
	}
	for _, f := range []fixture{
		{"runtime.gopanic", "panic"},
		{"panic", "panic"},
		{"runtime.gopanicx", "runtime.gopanicx"},
		{"xruntime.gopanic", "xruntime.gopanic"},
		{"runtime.gopanic-fm", "runtime.gopanic-fm"},
	} {
		if err := add(f); err != nil {
			return err
		}
	}
	shapes := []string{"[]", "[go.shape.int]", "[go.shape.[]int]", "[T[Pair[€],map[string][]int]]"}
	heads := []string{"", "runtime.gopanic", "process.日本", "pkg.(*Type"}
	tails := []string{"", ".func1", ").Method", "-fm", ".δ"}
	middles := []string{"", ".Method", ").Op", ".méthode"}
	for _, head := range heads {
		for _, tail := range tails {
			for _, first := range shapes {
				if err := add(fixture{head + first + tail, head + "[...]" + tail}); err != nil {
					return err
				}
				for _, middle := range middles {
					for _, second := range shapes {
						name := head + first + middle + second + tail
						want := head + "[...]" + middle + "[...]" + tail
						if err := add(fixture{name, want}); err != nil {
							return err
						}
					}
				}
			}
		}
	}

	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_RUNTIME_PRINT_FUNCTION_NAME", file.Name()); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_RUNTIME_PRINT_FUNCTION_NAME")
	const test = "difftest/runtime/print-function-name/testdata/print_function_name_test.go"
	if err := check.TestInPackage("runtime", "TestGoLeanPrintFunctionName", test, "difftest/runtime/print-function-name/testdata/capture_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-runtime-print-function-name", len(wants), strings.NewReader(wire.String())) {
		if got != wants[i] {
			return fmt.Errorf("case %d: Lean = %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d deterministic printed function names.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
