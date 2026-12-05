package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Mode    int
	Tag     []byte
	WantOr  []byte
	WantAnd []byte
}

func run() error {
	var wire bytes.Buffer
	var cases []testCase
	var expected []string
	record := func(tag string, mode int) {
		rendered := [9]string{tag, "!" + tag, tag + " && other", tag + " || other"}[mode]
		recordRendering := func(wrap int) []byte {
			fmt.Fprint(&wire, wrap, " ", mode)
			for _, b := range []byte(rendered) {
				fmt.Fprint(&wire, " ", b)
			}
			fmt.Fprintln(&wire)
			if mode >= 4 {
				expected = append(expected, "panic")
				return nil
			}
			want := rendered
			if mode == wrap {
				want = "(" + rendered + ")"
			}
			var encoded strings.Builder
			encoded.WriteString("ok")
			for _, b := range []byte(want) {
				fmt.Fprint(&encoded, " ", b)
			}
			expected = append(expected, encoded.String())
			return []byte(want)
		}
		cases = append(cases, testCase{mode, []byte(tag), recordRendering(2), recordRendering(3)})
	}
	for _, tag := range []string{"", "linux", "\x00\xff", "日本語", "a || b"} {
		for mode := range 9 {
			record(tag, mode)
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			tag := make([]byte, random.Intn(32))
			random.Read(tag)
			record(string(tag), i%4)
		}
	}
	for i, got := range check.LeanRows("godiff-constraint-or-arg", len(expected), &wire) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	file, err := os.CreateTemp("", "golean-or-arg-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	encodeErr := json.NewEncoder(file).Encode(cases)
	closeErr := file.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_OR_ARG_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/go/build/constraint/or-arg/testdata/or_arg_test.go"
	if err := check.TestInPackage("go/build/constraint", "TestGoLeanBinaryArgs", fixture); err != nil {
		return err
	}
	fmt.Printf("%d Go and Lean cases matched per helper\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
