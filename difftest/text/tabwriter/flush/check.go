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
	"unicode/utf8"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type state struct {
	Length, Pos, Size, Width, Closer int
}

type testCase struct {
	Input                      state
	Prior, Strip, Mode, FailAt int
	Buffer                     []byte
	Code                       int
	Writes                     [][]byte
	After                      state
}

func spec(tc testCase) testCase {
	s := tc.Input
	var writes [][]byte
	if tc.Prior != 0 {
		writes = append(writes, tc.Buffer[:1])
		if s.Size > 0 {
			writes = append(writes, []byte{' '})
		}
	}
	writes = append(writes, tc.Buffer[tc.Prior:])
	if s.Size > 0 {
		writes = append(writes, nil)
		if s.Closer == 255 {
			s.Width += utf8.RuneCount(tc.Buffer[s.Pos:])
			if tc.Strip == 0 {
				s.Width -= 2
			}
		} else if s.Closer == ';' {
			s.Width++
		}
		if s.Closer != 0 {
			s.Pos, s.Closer = len(tc.Buffer), 0
		}
		s.Size, s.Width = 0, 0
	}
	tc.Writes = writes
	if tc.Mode != 0 && tc.FailAt > 0 && tc.FailAt <= len(writes) {
		tc.Code, tc.After = tc.Mode, s
		tc.Writes = writes[:tc.FailAt]
	}
	return tc
}

func render(tc testCase, s state) string {
	calls := make([]string, len(tc.Writes))
	for j, part := range tc.Writes {
		fields := make([]string, len(part))
		for k, b := range part {
			fields[k] = strconv.Itoa(int(b))
		}
		calls[j] = strings.Join(fields, ",")
	}
	return fmt.Sprintf("%d:%d,%d,%d,%d,%d:%d:%s", tc.Code, s.Length, s.Pos, s.Size, s.Width, s.Closer, len(calls), strings.Join(calls, ";"))
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(prior, strip, closer, mode, failAt int, body []byte) {
		buf := bytes.Clone(body)
		if prior != 0 {
			buf = append([]byte{'a'}, buf...)
		}
		s := state{len(buf), prior, len(body), 2, closer}
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d", strconv.IntSize, prior, s.Size, s.Width, s.Pos, s.Closer, strip, mode, failAt)
		for _, b := range buf {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		cases = append(cases, spec(testCase{Input: s, Prior: prior, Strip: strip, Mode: mode, FailAt: failAt, Buffer: buf}))
	}
	for prior := range 2 {
		for strip := range 2 {
			for _, closer := range []int{0, '>', ';', 255} {
				for mode := range 3 {
					for _, body := range [][]byte{nil, {0xff, 'a', 0xff}} {
						add(prior, strip, closer, mode, 1, body)
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			part := make([]byte, random.IntN(10))
			for i := range part {
				part[i] = byte(random.Uint32())
			}
			closer := [...]int{0, '>', ';', 255}[random.IntN(4)]
			add(random.IntN(2), random.IntN(2), closer, random.IntN(3), random.IntN(5), part)
		}
	}
	for i, got := range check.LeanRows("godiff-tabwriter-flush", len(cases), &input) {
		tc := cases[i]
		wrapped := render(tc, state{})
		if want := render(tc, tc.After) + "|" + wrapped + "|" + wrapped; got != want {
			return fmt.Errorf("case %d %+v: Lean returned %q, want %q", i, tc, got, want)
		}
	}
	dir, err := os.MkdirTemp("", "golean-tabwriter-flush-")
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
	if err := os.Setenv("GOLEAN_TABWRITER_FLUSH_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/text/tabwriter/flush/testdata/flush_test.go"
	if err := check.TestInPackage("text/tabwriter", "TestGoLeanFlush", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched all three flush entry points on %d cases each\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
