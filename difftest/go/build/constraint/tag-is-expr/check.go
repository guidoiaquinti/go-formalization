package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var wire bytes.Buffer
	expected := []string{"nil | nil | nil | nil | skip | not nil | and nil & tag | or tag | nil"}
	fmt.Fprintln(&wire, 0)
	record := func(tag string) {
		fmt.Fprint(&wire, 1)
		var result strings.Builder
		result.WriteString("tag")
		for _, b := range []byte(tag) {
			fmt.Fprint(&wire, " ", b)
			fmt.Fprint(&result, " ", b)
		}
		fmt.Fprintln(&wire)
		pair := result.String() + " & tag"
		expected = append(expected, strings.Join([]string{result.String(), result.String(), pair, pair, result.String(), "not " + result.String(), "and " + pair, "or tag | " + result.String()}, " | "))
	}
	for _, tag := range []string{"", "linux", "\x00\xff", "日本語", "a || b"} {
		record(tag)
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			tag := make([]byte, random.Intn(32))
			random.Read(tag)
			record(string(tag))
		}
	}

	file, err := os.CreateTemp("", "golean-tag-is-expr-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(wire.Bytes())
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_TAG_IS_EXPR_CASES", file.Name()); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-constraint-tag-is-expr", len(expected), &wire) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	const fixture = "difftest/go/build/constraint/tag-is-expr/testdata/tag_is_expr_test.go"
	if err := check.TestInPackage("go/build/constraint", "TestGoLeanExprMarkers", fixture); err != nil {
		return err
	}
	fmt.Printf("%d Go and Lean receiver cases matched per marker and %d tag constructor cases and %d cases matched per expression constructor\n", len(expected), len(expected)-1, len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
