package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Input, Route, Payload string
}

func run() error {
	var wire bytes.Buffer
	var cases []testCase
	record := func(line string) {
		wire.WriteByte('0')
		for _, b := range []byte(line) {
			fmt.Fprint(&wire, " ", b)
		}
		wire.WriteByte('\n')
		cases = append(cases, testCase{Input: line})
	}
	prefixes := []string{"//go:build", "// +build", "//+build", "//\u00a0+build", "// go:build", " //go:build", "", "//go:buildx"}
	for _, prefix := range prefixes {
		for _, body := range []string{"", " linux && !cgo", " a )", " a ||", " !", " linux,amd64 windows", "\t日本語", " \xff", " a\n b"} {
			for _, end := range []string{"", "\n", "\r\n"} {
				record(prefix + body + end)
			}
		}
	}
	record("// +build " + strings.Repeat("a,", 101) + "b")
	record("//go:build " + strings.Repeat("a || ", 1000) + "b")
	pieces := []string{"(a || b)", "a", "日本語", "&&", "||", "!", ",", " ", "\t", ")", "\xff"}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			var line strings.Builder
			line.WriteString(prefixes[i%len(prefixes)])
			line.WriteByte(' ')
			for range random.Intn(12) {
				line.WriteString(pieces[random.Intn(len(pieces))])
			}
			record(line.String())
		}
	}
	for i, got := range check.LeanRows("godiff-constraint-parse", len(cases), &wire) {
		route, encoded, _ := strings.Cut(got, " ")
		payload := make([]byte, 0)
		for _, field := range strings.Fields(encoded) {
			b, err := strconv.ParseUint(field, 10, 8)
			if err != nil {
				return err
			}
			payload = append(payload, byte(b))
		}
		cases[i].Route, cases[i].Payload = route, string(payload)
	}
	file, err := os.CreateTemp("", "golean-constraint-parse-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	encodeErr := gob.NewEncoder(file).Encode(cases)
	closeErr := file.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_CONSTRAINT_PARSE_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/go/build/constraint/parse/testdata/parse_test.go"
	if err := check.TestInPackage("go/build/constraint", "TestGoLeanConstraintParse", fixture); err != nil {
		return err
	}
	fmt.Printf("%d Go and Lean directive parse cases matched\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
