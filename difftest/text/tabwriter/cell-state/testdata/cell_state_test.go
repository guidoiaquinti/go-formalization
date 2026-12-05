package tabwriter

import (
	"bytes"
	"encoding/json"
	"os"
	"slices"
	"testing"
)

type cellOracleState struct {
	Size, Width int
	Hard        bool
}

func oracleCell(s cellOracleState) cell {
	return cell{size: s.Size, width: s.Width, htab: s.Hard}
}

func oracleLines(lines [][]cellOracleState) [][]cell {
	var result [][]cell
	for _, line := range lines {
		var converted []cell
		for _, s := range line {
			converted = append(converted, oracleCell(s))
		}
		result = append(result, converted)
	}
	return result
}

func TestGoLeanCellState(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TABWRITER_CELL_STATE_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Cell                   cellOracleState
		Tab, Reuse             bool
		Buffer, Text, Appended []byte
		Lines, Finished        [][]cellOracleState
		AppendCell, Current    cellOracleState
		Count                  int
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		writer := Writer{buf: bytes.Clone(tc.Buffer), cell: oracleCell(tc.Cell)}
		text := tc.Text
		if tc.Reuse {
			backing := append(bytes.Clone(tc.Buffer), tc.Text...)
			writer.buf = backing[:len(tc.Buffer)]
			text = backing[len(tc.Buffer):]
		}
		writer.append(text)
		if !bytes.Equal(writer.buf, tc.Appended) || writer.cell != oracleCell(tc.AppendCell) {
			t.Fatalf("case %d append: buffer %x and cell %+v, want %x and %+v", i, writer.buf, writer.cell, tc.Appended, tc.AppendCell)
		}
		writer = Writer{lines: oracleLines(tc.Lines), cell: oracleCell(tc.Cell)}
		count := -1
		panicked := func() (panicked bool) {
			defer func() { panicked = recover() != nil }()
			count = writer.terminateCell(tc.Tab)
			return false
		}()
		if panicked != (tc.Count < 0) || count != tc.Count ||
			writer.cell != oracleCell(tc.Current) ||
			!slices.EqualFunc(writer.lines, oracleLines(tc.Finished), slices.Equal[[]cell]) {
			t.Fatalf("case %d terminateCell: count %d, panic %v, state %+v and lines %+v", i, count, panicked, writer.cell, writer.lines)
		}
	}
}
