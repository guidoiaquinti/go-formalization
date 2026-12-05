package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Input   string
	Version uint32
	Code    int
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(header string, version uint32, code int) {
		input.WriteByte('0')
		for i := range len(header) {
			fmt.Fprintf(&input, " %d", header[i])
		}
		input.WriteByte('\n')
		cases = append(cases, testCase{header, version, code})
	}
	for _, spec := range []testCase{
		{"", 0, 1}, {"go1.26 trace\x00\x00\x00", 0, 1},
		{"go\n1.26 trace\x00\x00\x00", 0, 1}, {"go 1.\n26 trace\x00\x00\x00", 0, 1},
		{"go 1.+26 trace\x00\x00\x00", 0, 1}, {"go 1.-26 trace\x00\x00\x00", 0, 1},
		{"go 1.4294967296 trace\x00\x00\x00", 0, 1},
		{"go 1.18446744073709551616 trace\x00\x00\x00", 0, 1},
		{"go 1.4294967295 trace\x00\x00\x00", 4294967295, 2},
		{"go 1.26\ntrace\x00\x00\x00", 26, 1}, {"go 1.26", 26, 1},
	} {
		add(spec.Input, spec.Version, spec.Code)
	}
	for v := range 64 {
		code := 2
		switch v {
		case 11, 19, 21, 22, 23, 25, 26:
			code = 0
		}
		add(fmt.Sprintf("go\t 1.\v%04d\r\ftrace\x00\x00\x00tail", v), uint32(v), code)
		add(fmt.Sprintf("go 1.%d trace\x00\x00", v), uint32(v), 1)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 20000 {
			v := random.Uint32()
			if j%2 == 0 {
				v %= 32
			}
			code := 2
			switch v {
			case 11, 19, 21, 22, 23, 25, 26:
				code = 0
			}
			switch j % 4 {
			case 0:
				add(fmt.Sprintf("go 1.%d trace\x00\x00\x00", v), v, code)
			case 1:
				add(fmt.Sprintf("go\t1. %d  trace\x00\x00\x00\n", v), v, code)
			case 2:
				add(fmt.Sprintf("go 1.%d trace\x00\x00!", v), v, 1)
			case 3:
				add(fmt.Sprintf("no 1.%d trace\x00\x00\x00", v), 0, 1)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-trace-read-header", len(cases), &input) {
		c := cases[i]
		result := "-"
		if c.Code == 0 {
			table := uint32(0)
			switch c.Version {
			case 22, 23, 25, 26:
				table = c.Version
			}
			result = fmt.Sprintf("1:%d:%d", c.Version, table)
		}
		if want := fmt.Sprintf("%d %d %s %d", c.Version, c.Code, result, c.Code); got != want {
			return fmt.Errorf("input %q: Lean=%q want %q", c.Input, got, want)
		}
	}
	dir, err := os.MkdirTemp("", "golean-trace-read-header-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	data, err := json.Marshal(cases)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "cases.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_TRACE_READ_HEADER_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/version/read-header/testdata/read_header_test.go"
	if err := check.TestInPackage("internal/trace/version", "TestGoLeanReadHeader", fixture); err != nil {
		return err
	}
	const readerFixture = "difftest/internal/trace/version/read-header/testdata/new_reader_test.go"
	if err := check.TestInPackage("internal/trace/raw", "TestGoLeanNewReader", readerFixture); err != nil {
		return err
	}
	fmt.Printf("Matched %d trace ReadHeader and NewReader profiles\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
