package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"unicode/utf8"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type state struct {
	Width, Pos int
	Closer     byte
}

type testCase struct {
	Input       state
	Buffer      []byte
	Strip       bool
	Update, End *state
}

func spec(input state, buffer []byte, strip bool) testCase {
	tc := testCase{Input: input, Buffer: buffer, Strip: strip}
	if 0 <= input.Pos && input.Pos <= len(buffer) {
		tc.Update = &state{input.Width + utf8.RuneCount(buffer[input.Pos:]), len(buffer), input.Closer}
	}
	tc.End = &state{input.Width, len(buffer), 0}
	switch input.Closer {
	case 255:
		if tc.Update == nil {
			tc.End = nil
		} else {
			tc.End.Width = tc.Update.Width
			if !strip {
				tc.End.Width -= 2
			}
		}
	case ';':
		tc.End.Width++
	}
	return tc
}

func render(s *state) string {
	if s == nil {
		return "panic"
	}
	return fmt.Sprintf("%d %d %d", s.Width, s.Pos, s.Closer)
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(s state, buf []byte, strip bool) {
		flag := 0
		if strip {
			flag = 1
		}
		fmt.Fprintf(&input, "%d %d %d %d %d", strconv.IntSize, s.Width, s.Pos, s.Closer, flag)
		for _, b := range buf {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		cases = append(cases, spec(s, buf, strip))
	}
	for _, buf := range [][]byte{nil, []byte("aλ🐈"), {0xff, 0xe2, 0x80}, {0xff, 'a', 0xff}} {
		for _, pos := range []int{-1, 0, len(buf), len(buf) + 1} {
			for _, width := range []int{math.MinInt, -1, 0, math.MaxInt} {
				for _, closer := range []byte{0, '>', ';', 255} {
					add(state{width, pos, closer}, buf, false)
					add(state{width, pos, closer}, buf, true)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			buf := make([]byte, random.IntN(33))
			for i := range buf {
				buf[i] = byte(random.Uint32())
			}
			closers := [...]byte{byte(random.Uint32()), '>', ';', 255}
			s := state{int(random.Uint64()), random.IntN(len(buf)+3) - 1, closers[random.IntN(len(closers))]}
			add(s, buf, random.IntN(2) != 0)
		}
	}
	for i, got := range check.LeanRows("godiff-tabwriter-escape-width", len(cases), &input) {
		tc := cases[i]
		if want := render(tc.Update) + "|" + render(tc.End); got != want {
			return fmt.Errorf("case %d %+v: Lean returned %q, want %q", i, tc, got, want)
		}
	}
	dir, err := os.MkdirTemp("", "golean-tabwriter-escape-width-")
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
	if err := os.Setenv("GOLEAN_TABWRITER_ESCAPE_WIDTH_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/text/tabwriter/escape-width/testdata/escape_width_test.go"
	if err := check.TestInPackage("text/tabwriter", "TestGoLeanEscapeWidth", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched updateWidth and endEscape on %d cases each\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
