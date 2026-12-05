package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type cell struct{ Size, Width, Hard int }

type testCase struct {
	Align, Indent, Debug, Minimum, Padding, Discard int
	Pad                                             byte
	TabWidth, Current, Pos, Start, Stop             int
	Widths                                          []int
	Lines                                           [][]cell
	Buffer                                          []byte
	End                                             int
	Calls                                           [][]byte
}

func spec(tc testCase) testCase {
	pos := tc.Pos
	emit := func(data []byte) { tc.Calls = append(tc.Calls, data) }
	for i := tc.Start; i < tc.Stop; i++ {
		widths := slices.Clone(tc.Widths)
		for j := len(widths); j+1 < len(tc.Lines[i]); j++ {
			// A column's contiguous block can be found independently for each row.
			left, right := i, i+1
			for left > tc.Start && len(tc.Lines[left-1]) > j+1 {
				left--
			}
			for right < tc.Stop && len(tc.Lines[right]) > j+1 {
				right++
			}
			width, empty := tc.Minimum, true
			for _, row := range tc.Lines[left:right] {
				c := row[j]
				width = max(width, c.Width+tc.Padding)
				empty = empty && c.Width == 0 && c.Hard == 0
			}
			if tc.Discard != 0 && empty {
				width = 0
			}
			widths = append(widths, width)
		}
		indent := tc.Indent != 0
		for j, c := range tc.Lines[i] {
			if j > 0 && tc.Debug != 0 {
				emit([]byte("|"))
			}
			content := tc.Buffer[pos : pos+c.Size]
			pos += c.Size
			if c.Size > 0 {
				indent = false
				if tc.Align == 0 {
					emit(content)
				}
			}
			if j < len(widths) {
				n, pad := widths[j]-c.Width, tc.Pad
				if indent || tc.Pad == '\t' {
					pad = '\t'
					if tc.TabWidth > 0 {
						stop := (widths[j] + tc.TabWidth - 1) / tc.TabWidth
						n = stop - c.Width/tc.TabWidth
					}
				}
				if pad != '\t' || tc.TabWidth > 0 {
					for n > 8 {
						emit(bytes.Repeat([]byte{pad}, 8))
						n -= 8
					}
					emit(bytes.Repeat([]byte{pad}, n))
				}
			}
			if c.Size > 0 && tc.Align != 0 {
				emit(content)
			}
		}
		if i+1 == len(tc.Lines) {
			emit(tc.Buffer[pos : pos+tc.Current])
			pos += tc.Current
		} else {
			emit([]byte("\n"))
		}
	}
	tc.End = pos
	return tc
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d %d %d %d %d", tc.Align, tc.Indent, tc.Debug,
			tc.Pad, tc.TabWidth, tc.Current, tc.Pos, tc.Start, tc.Stop, tc.Minimum, tc.Padding, tc.Discard, len(tc.Widths))
		for _, width := range tc.Widths {
			fmt.Fprintf(&input, " %d", width)
		}
		for _, line := range tc.Lines {
			for _, c := range line {
				fmt.Fprintf(&input, " %d %d %d", c.Size, c.Width, c.Hard)
			}
			fmt.Fprint(&input, " -1")
		}
		fmt.Fprint(&input, " -2")
		for _, b := range tc.Buffer {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		cases = append(cases, spec(tc))
	}
	add(testCase{})
	add(testCase{Lines: [][]cell{{}}, Stop: 1, Buffer: []byte("out"), Current: 3})
	add(testCase{Lines: [][]cell{{{0, 0, 0}, {1, 1, 1}}, {{1, 1, 0}}}, Pos: 1, Stop: 2,
		Widths: []int{9, 2}, Buffer: []byte("abc!"), Current: 1, Debug: 1, Indent: 1, TabWidth: 4, Pad: ' '})
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			tc := testCase{
				Align: random.IntN(2), Indent: random.IntN(2), Debug: random.IntN(2),
				Minimum: random.IntN(12), Padding: random.IntN(4), Discard: random.IntN(2),
				Pad: [...]byte{' ', '.', '\t'}[random.IntN(3)], TabWidth: random.IntN(9), Current: random.IntN(5),
				Widths: make([]int, random.IntN(3)), Lines: make([][]cell, random.IntN(6)),
			}
			for i := range tc.Widths {
				tc.Widths[i] = 4 + random.IntN(24)
			}
			tc.Start = random.IntN(len(tc.Lines) + 1)
			tc.Stop = tc.Start + random.IntN(len(tc.Lines)-tc.Start+1)
			for i := range tc.Lines {
				tc.Lines[i] = make([]cell, random.IntN(5))
				for j := range tc.Lines[i] {
					n := random.IntN(5)
					tc.Lines[i][j] = cell{n, n, random.IntN(2)}
					for range n {
						tc.Buffer = append(tc.Buffer, byte(random.Uint32()))
					}
					if i < tc.Start {
						tc.Pos += n
					}
				}
			}
			for range tc.Current {
				tc.Buffer = append(tc.Buffer, byte(random.Uint32()))
			}
			add(tc)
		}
	}
	for i, got := range check.LeanRows("godiff-tabwriter-format", len(cases), &input) {
		tc := cases[i]
		calls := make([]string, len(tc.Calls))
		for j, part := range tc.Calls {
			fields := make([]string, len(part))
			for k, b := range part {
				fields[k] = strconv.Itoa(int(b))
			}
			calls[j] = strings.Join(fields, ",")
		}
		if want := fmt.Sprintf("%d|%d|%s", tc.End, len(calls), strings.Join(calls, ";")); got != want {
			return fmt.Errorf("case %d %+v: Lean returned %q, want %q", i, tc, got, want)
		}
	}
	dir, err := os.MkdirTemp("", "golean-tabwriter-format-")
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
	if err := os.Setenv("GOLEAN_TABWRITER_FORMAT_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/text/tabwriter/format/testdata/format_test.go"
	if err := check.TestInPackage("text/tabwriter", "TestGoLeanFormat", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched format on %d cases\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
