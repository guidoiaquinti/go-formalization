package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Op, Mode, FailAt, Value, Width, Text, Cell int
	Tabs                                       bool
	Data                                       []byte
	Code                                       int
	Writes                                     [][]byte
}

func spec(tc testCase) testCase {
	if tc.Op == 0 {
		tc.Writes = [][]byte{tc.Data}
		tc.FailAt = 1
	} else {
		count, data := tc.Value, tc.Data
		if tc.Op == 2 {
			pad := byte(tc.Value)
			count = tc.Cell - tc.Text
			if pad == '\t' || tc.Tabs {
				if tc.Width == 0 {
					return tc
				}
				pad = '\t'
				grid := (tc.Cell + tc.Width - 1) / tc.Width
				count = grid*tc.Width - tc.Text
				if count < 0 {
					tc.Code = 4
					return tc
				}
				count = (count + tc.Width - 1) / tc.Width
			}
			data = bytes.Repeat([]byte{pad}, 8)
		}
		if count < 0 {
			tc.Code = 3
			return tc
		}
		chunks := max(1, (count+len(data)-1)/len(data))
		for i := range chunks {
			tc.Writes = append(tc.Writes, data[:min(count-i*len(data), len(data))])
		}
	}
	if tc.FailAt > 0 && tc.FailAt <= len(tc.Writes) && tc.Mode != 0 {
		tc.Writes = tc.Writes[:tc.FailAt]
		tc.Code = 1
		if tc.Mode == 3 {
			tc.Code = 2
		}
	}
	return tc
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		tabs := 0
		if tc.Tabs {
			tabs = 1
		}
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d", tc.Op, tc.Mode, tc.FailAt, tc.Value, tc.Width, tc.Text, tc.Cell, tabs)
		for _, b := range tc.Data {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		cases = append(cases, spec(tc))
	}
	for mode := range 4 {
		add(testCase{Op: 0, Mode: mode})
		for _, count := range []int{-1, 0, 1, 8, 9, 16, 17} {
			for fail := range 4 {
				add(testCase{Op: 1, Mode: mode, FailAt: fail, Value: count, Data: []byte("abcdefgh")})
			}
		}
		for _, text := range []int{0, 7, 8, 9, 16} {
			for _, width := range []int{0, 1, 8} {
				for _, pad := range []int{9, 32} {
					add(testCase{Op: 2, Mode: mode, FailAt: 1, Value: pad, Width: width, Text: text, Cell: 7})
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			part := make([]byte, 1+random.IntN(10))
			for i := range part {
				part[i] = byte(random.Uint32())
			}
			mode, fail := random.IntN(4), random.IntN(7)
			add(testCase{Op: 0, Mode: mode, Data: part})
			add(testCase{Op: 1, Mode: mode, FailAt: fail, Value: random.IntN(40) - 1, Data: part})
			add(testCase{Op: 2, Mode: mode, FailAt: fail, Value: random.IntN(256),
				Width: random.IntN(12), Text: random.IntN(40), Cell: random.IntN(40), Tabs: random.IntN(2) != 0})
		}
	}
	for i, got := range check.LeanRows("godiff-tabwriter-output", len(cases), &input) {
		tc := cases[i]
		calls := make([]string, len(tc.Writes))
		for j, part := range tc.Writes {
			fields := make([]string, len(part))
			for k, b := range part {
				fields[k] = strconv.Itoa(int(b))
			}
			calls[j] = strings.Join(fields, ",")
		}
		if want := fmt.Sprintf("%d|%d|%s", tc.Code, len(calls), strings.Join(calls, ";")); got != want {
			return fmt.Errorf("case %d %+v: Lean returned %q, want %q", i, tc, got, want)
		}
	}
	dir, err := os.MkdirTemp("", "golean-tabwriter-output-")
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
	if err := os.Setenv("GOLEAN_TABWRITER_OUTPUT_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/text/tabwriter/output/testdata/output_test.go"
	if err := check.TestInPackage("text/tabwriter", "TestGoLeanOutput", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched tabwriter output on %d total cases\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
