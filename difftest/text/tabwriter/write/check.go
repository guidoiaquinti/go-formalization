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

type cell struct{ Size, Width, Hard int }

type testCase struct {
	Input, Buffer                         []byte
	Strip, HTML, Debug, Mode, FailAt      int
	Count, Code, Pos, Size, Width, Closer int
	Lines                                 [][]cell
	Calls                                 [][]byte
}

func profile(kind, strip, html, debug, mode int, body []byte) testCase {
	tc := testCase{Strip: strip, HTML: html, Debug: debug, Mode: mode, Lines: [][]cell{{}}}
	join := func(parts ...[]byte) []byte { return bytes.Join(parts, nil) }
	first := []byte("a")
	tail := []byte("z")
	tc.Buffer = bytes.Clone(body)
	switch kind {
	case 0:
		tc.Input, tc.Size = body, len(body)
	case 1, 2:
		sep := byte('\t')
		if kind == 2 {
			sep = '\v'
		}
		tc.Input = join(body, []byte{sep}, tail)
		tc.Buffer = join(body, tail)
		tc.Pos, tc.Size = len(body), len(tail)
		tc.Lines[0] = []cell{{len(body), utf8.RuneCount(body), 2 - kind}}
	case 3, 4:
		sep := byte('\n')
		if kind == 4 {
			sep = '\f'
		}
		tc.Input = join(body, []byte{sep}, tail)
		end := len(body) + 1
		if len(body) != 0 {
			tc.Calls = append(tc.Calls, body)
		}
		tc.Calls = append(tc.Calls, []byte{'\n'}, nil)
		if kind == 4 && debug != 0 {
			tc.Calls = append(tc.Calls, []byte("---\n"))
		}
		tc.Buffer, tc.Size = tail, len(tail)
		if mode != 0 {
			tc.FailAt = 1
			if kind == 4 && debug != 0 {
				tc.FailAt = len(tc.Calls)
			}
			tc.Code, tc.Count = 1, end
			if mode == 3 {
				tc.Code = 2
			}
			tc.Calls = tc.Calls[:tc.FailAt]
			if tc.FailAt == 1 {
				tc.Buffer, tc.Pos, tc.Size = body, len(body), 0
				tc.Lines = [][]cell{{{len(body), utf8.RuneCount(body), 0}}, {}}
			} else {
				tc.Buffer, tc.Size = nil, 0
			}
		}
	case 5, 6:
		end := []byte{255}
		if kind == 6 {
			end = nil
		}
		tc.Input = join(first, []byte{255}, body, end, tail)
		tc.Buffer = tc.Input
		if strip != 0 {
			strippedEnd := tail
			tc.Buffer = join(first, body, strippedEnd)
		}
		tc.Pos, tc.Width = len(first), 1
		tc.Size = len(tc.Buffer)
		if kind == 5 {
			tc.Pos = len(tc.Buffer) - len(tail)
			tc.Width += utf8.RuneCount(body)
		} else {
			tc.Closer = 255
		}
	case 7, 8:
		open, close := byte('<'), byte('>')
		if kind == 8 {
			open, close = '&', ';'
		}
		tc.Input = join(first, []byte{open}, body, []byte{close}, tail)
		tc.Buffer, tc.Size = tc.Input, len(tc.Input)
		if html != 0 {
			tc.Pos, tc.Width = len(tc.Buffer)-len(tail), 1
			if kind == 8 {
				tc.Width++
			}
		}
	case 9:
		tc.Input = join(first, []byte{'\t'}, body, []byte{'\n'}, tail)
		tc.Buffer = join(first, body, tail)
		tc.Pos, tc.Size = len(first)+len(body), len(tail)
		tc.Lines = [][]cell{{{1, 1, 1}, {len(body), utf8.RuneCount(body), 0}}, {}}
	case 10:
		tc.Input = join(first, []byte{255, '\t', '\f', 255}, tail)
		tc.Buffer, tc.Pos, tc.Size, tc.Width = tc.Input, 5, 6, 3
		if strip != 0 {
			tc.Buffer, tc.Pos, tc.Size = []byte{'a', '\t', '\f', 'z'}, 3, 4
		}
	case 11:
		tc.Input = join(first, []byte{'\t'}, body, []byte{'\f'}, tail)
		tc.Calls = [][]byte{first, {' '}}
		if debug != 0 {
			tc.Calls = append(tc.Calls, []byte("|"))
		}
		if len(body) != 0 {
			tc.Calls = append(tc.Calls, body)
		}
		tc.Calls = append(tc.Calls, []byte("\n"), nil)
		if debug != 0 {
			tc.Calls = append(tc.Calls, []byte("---\n"))
		}
		tc.Buffer, tc.Size = tail, len(tail)
	}
	if tc.Code == 0 {
		tc.Count = len(tc.Input)
	}
	return tc
}

func render(data []byte) string {
	fields := make([]string, len(data))
	for i, b := range data {
		fields[i] = strconv.Itoa(int(b))
	}
	return strings.Join(fields, ",")
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(kind, strip, html, debug, mode int, body []byte) {
		tc := profile(kind, strip, html, debug, mode, body)
		fmt.Fprintf(&input, "%d %d %d %d %d %d", strconv.IntSize, strip, html, debug, mode, tc.FailAt)
		for _, b := range tc.Input {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		cases = append(cases, tc)
	}
	for kind := range 12 {
		for flags := range 8 {
			for _, body := range [][]byte{nil, []byte("λ猫"), {0, 0xe2, 0x80}} {
				mode := 0
				if kind == 3 || kind == 4 {
					mode = [...]int{0, 1, 3}[flags%3]
				}
				add(kind, flags&1, (flags>>1)&1, (flags>>2)&1, mode, body)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			part := make([]byte, random.IntN(22))
			for i := range part {
				b := byte(random.Uint32())
				switch b {
				case 9, 10, 11, 12, 38, 59, 60, 62, 255:
					b = 'x'
				}
				part[i] = b
			}
			kind, mode := random.IntN(12), 0
			if kind == 3 || kind == 4 {
				mode = [...]int{0, 1, 3}[random.IntN(3)]
			}
			add(kind, random.IntN(2), random.IntN(2), random.IntN(2), mode, part)
		}
	}
	for i, got := range check.LeanRows("godiff-tabwriter-write", len(cases), &input) {
		tc := cases[i]
		calls := make([]string, len(tc.Calls))
		for j, data := range tc.Calls {
			calls[j] = render(data)
		}
		lines := make([]string, len(tc.Lines))
		for j, line := range tc.Lines {
			fields := make([]string, len(line))
			for k, c := range line {
				fields[k] = fmt.Sprintf("%d,%d,%d", c.Size, c.Width, c.Hard)
			}
			lines[j] = strings.Join(fields, "/")
		}
		if want := fmt.Sprintf("%d|%d|%s|%d,%d,%d,%d|%d:%s|%d:%s", tc.Count, tc.Code, render(tc.Buffer),
			tc.Pos, tc.Size, tc.Width, tc.Closer, len(lines), strings.Join(lines, ";"), len(calls), strings.Join(calls, ";")); got != want {
			return fmt.Errorf("case %d %+v: Lean returned %q, want %q", i, tc, got, want)
		}
	}
	dir, err := os.MkdirTemp("", "golean-tabwriter-write-")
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
	if err := os.Setenv("GOLEAN_TABWRITER_WRITE_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/text/tabwriter/write/testdata/write_test.go"
	if err := check.TestInPackage("text/tabwriter", "TestGoLeanWrite", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched Writer.Write on %d cases\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
