package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	file, err := os.CreateTemp("", "golean-runtime-descriptors-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_RUNTIME_DESCRIPTOR_OUTPUT", file.Name()); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_RUNTIME_DESCRIPTOR_OUTPUT")
	const dir = "difftest/runtime/func-descriptors/testdata/"
	if err := check.TestInPackage("runtime", "TestGoLeanFuncDescriptors", dir+"export_test.go", dir+"func_descriptors_test.go"); err != nil {
		return err
	}
	data, err := os.ReadFile(file.Name())
	if err != nil {
		return err
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if len(lines) != 4 {
		return fmt.Errorf("expected four descriptor fixture rows, received %d", len(lines))
	}
	var input strings.Builder
	var wants []string
	for _, line := range lines {
		fixture, want, ok := strings.Cut(line, "|")
		if !ok {
			return fmt.Errorf("bad descriptor fixture %q", line)
		}
		fmt.Fprintln(&input, fixture)
		wants = append(wants, want)
	}
	for i, got := range check.LeanRows("godiff-runtime-func-descriptors", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("descriptor %d: Lean = %q, want %q", i, got, wants[i])
		}
	}
	fmt.Println("Go and Lean agree on four genuine descriptors, with an additional Go nil raw check.")
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
