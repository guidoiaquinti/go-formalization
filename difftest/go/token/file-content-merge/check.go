package main

import (
	"bytes"
	"fmt"
	"go/token"
	"log"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func show(lines []int) string {
	if lines == nil {
		return "nil"
	}
	parts := make([]string, len(lines))
	for i, value := range lines {
		parts[i] = strconv.Itoa(value)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func boundaries(content []byte) []int {
	var lines []int
	for start := 0; start < len(content); {
		lines = append(lines, start)
		next := bytes.IndexByte(content[start:], '\n')
		if next == -1 {
			break
		}
		start += next + 1
	}
	return lines
}

func merge(file *token.File, line int) (raised any) {
	defer func() { raised = recover() }()
	file.MergeLine(line)
	return nil
}

func main() {
	var input strings.Builder
	var rows, wants []string
	appendCase := func(content []byte, old []int, line int) {
		fset := token.NewFileSet()
		contentFile := fset.AddFile("content.go", -1, len(content))
		contentFile.SetLinesForContent(content)
		want := boundaries(content)
		if got := contentFile.Lines(); (got == nil) != (want == nil) || !slices.Equal(got, want) {
			log.Fatalf("content=%q: got %s, want %s", content, show(got), show(want))
		}
		mergeFile := fset.AddFile("merge.go", -1, 100)
		installed := slices.Clone(old)
		if !mergeFile.SetLines(installed) {
			log.Fatalf("fixture line table rejected: %v", old)
		}
		outcome, expectedPanic, merged := "ok", "", old
		switch {
		case line < 1:
			outcome = "low"
			expectedPanic = fmt.Sprintf("invalid line number %d (should be >= 1)", line)
		case line >= len(old):
			outcome = "high"
			expectedPanic = fmt.Sprintf("invalid line number %d (should be < %d)", line, len(old))
		default:
			merged = slices.Delete(slices.Clone(old), line, line+1)
		}
		raised := merge(mergeFile, line)
		if expectedPanic == "" && raised != nil || expectedPanic != "" && raised != expectedPanic {
			log.Fatalf("MergeLine(%d), old %s: panic %v, want %q", line, show(old), raised, expectedPanic)
		}
		if got := mergeFile.Lines(); (got == nil) != (merged == nil) || !slices.Equal(got, merged) || cap(got) != cap(installed) {
			log.Fatalf("MergeLine(%d), old %s: got %s (cap %d), want %s (cap %d)", line, show(old), show(got), cap(got), show(merged), cap(installed))
		} else if len(got) > 0 && &got[0] != &installed[0] {
			log.Fatal("MergeLine replaced backing array")
		}

		var row strings.Builder
		present := 0
		if old != nil {
			present = 1
		}
		fmt.Fprintf(&row, "%d %d %d", line, present, len(content))
		for _, b := range content {
			fmt.Fprintf(&row, " %d", b)
		}
		for _, off := range old {
			fmt.Fprintf(&row, " %d", off)
		}
		wire := row.String()
		fmt.Fprintln(&input, wire)
		rows = append(rows, wire)
		wants = append(wants, fmt.Sprintf("%s %s %s", show(want), outcome, show(merged)))
	}

	for _, content := range []string{"", "\n", "\n\n", "a\n", "\na", "\r\n\xff\x00", "//line other:88\nabc\n"} {
		for _, old := range [][]int{nil, {}, {0}, {0, 1, 10, 99}} {
			for _, line := range []int{math.MinInt, 0, 1, 2, 3, 4, math.MaxInt} {
				appendCase([]byte(content), old, line)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			content := make([]byte, random.IntN(21))
			for i := range content {
				if random.IntN(4) == 0 {
					content[i] = '\n'
				} else {
					content[i] = byte(random.Uint32())
				}
			}
			old := make([]int, random.IntN(10))
			for i := range old {
				old[i] = 10*i + random.IntN(10)
			}
			appendCase(content, old, random.IntN(len(old)+4)-1)
		}
	}
	for i, got := range check.LeanRows("godiff-go-token-file-content-merge", len(rows), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("case [%s]: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Printf("%d File.SetLinesForContent and File.MergeLine profiles agreed in Go and Lean\n", len(rows))
}
