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
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type cellState struct {
	Size, Width int
	Hard        bool
}

type testCase struct {
	Cell                cellState
	Tab, Reuse          bool
	Buffer, Text        []byte
	Lines               [][]cellState
	Appended            []byte
	AppendCell, Current cellState
	Finished            [][]cellState
	Count               int
}

func flag(value bool) int {
	if value {
		return 1
	}
	return 0
}

func renderCell(cell cellState) string {
	return fmt.Sprintf("%d,%d,%d", cell.Size, cell.Width, flag(cell.Hard))
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(c cellState, tab, reuse bool, lines int, buffer, text []byte) {
		tc := testCase{
			Cell: c, Tab: tab, Reuse: reuse, Buffer: buffer, Text: text,
			Appended:   append(bytes.Clone(buffer), text...),
			AppendCell: cellState{c.Size + len(text), c.Width, c.Hard},
			Current:    cellState{c.Size, c.Width, tab}, Count: -1,
		}
		for i := range lines {
			tc.Lines = append(tc.Lines, []cellState{{i, i + 1, false}})
			tc.Finished = append(tc.Finished, []cellState{{i, i + 1, false}})
		}
		if lines != 0 {
			tc.Finished[lines-1] = append(tc.Finished[lines-1], tc.Current)
			tc.Current, tc.Count = cellState{}, 2
		}
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d", strconv.IntSize, c.Size, c.Width, flag(c.Hard), flag(tab), lines, len(buffer))
		for _, data := range [][]byte{buffer, text} {
			for _, b := range data {
				fmt.Fprintf(&input, " %d", b)
			}
		}
		fmt.Fprintln(&input)
		cases = append(cases, tc)
	}
	for _, size := range []int{math.MinInt, -1, 0, math.MaxInt} {
		for lines := range 3 {
			for _, tab := range []bool{false, true} {
				for _, reuse := range []bool{false, true} {
					add(cellState{size, size, !tab}, tab, reuse, lines, nil, nil)
					add(cellState{size, 17, !tab}, tab, reuse, lines, []byte{255}, []byte{0, 128})
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			part := make([]byte, random.IntN(33))
			for i := range part {
				part[i] = byte(random.Uint32())
			}
			split := random.IntN(len(part) + 1)
			c := cellState{int(random.Uint64()), int(random.Uint64()), random.IntN(2) != 0}
			add(c, random.IntN(2) != 0, random.IntN(2) != 0, random.IntN(5), part[:split], part[split:])
		}
	}
	for i, got := range check.LeanRows("godiff-tabwriter-cell-state", len(cases), &input) {
		tc := cases[i]
		buf := make([]string, len(tc.Appended))
		for j, b := range tc.Appended {
			buf[j] = strconv.Itoa(int(b))
		}
		lines := make([]string, len(tc.Finished))
		for j, line := range tc.Finished {
			cells := make([]string, len(line))
			for k, cell := range line {
				cells[k] = renderCell(cell)
			}
			lines[j] = strings.Join(cells, "/")
		}
		count := "-"
		if tc.Count >= 0 {
			count = strconv.Itoa(tc.Count)
		}
		if want := fmt.Sprintf("%s|%s|%s|%s|%s", strings.Join(buf, ","), renderCell(tc.AppendCell), count, strings.Join(lines, ";"), renderCell(tc.Current)); got != want {
			return fmt.Errorf("case %d %+v: Lean returned %q, want %q", i, tc, got, want)
		}
	}
	dir, err := os.MkdirTemp("", "golean-tabwriter-cell-state-")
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
	if err := os.Setenv("GOLEAN_TABWRITER_CELL_STATE_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/text/tabwriter/cell-state/testdata/cell_state_test.go"
	if err := check.TestInPackage("text/tabwriter", "TestGoLeanCellState", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched append and terminateCell on %d cases each\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
