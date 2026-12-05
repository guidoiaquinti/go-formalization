package main

import (
	"fmt"
	"go/token"
	"log"
	"math"
	"math/rand/v2"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var names = []string{"", "a.go", "\xff\x00()"}

func catch(call func()) (raised any) {
	defer func() { raised = recover() }()
	call()
	return nil
}

func encode(value string) string {
	parts := make([]string, len(value))
	for i := range len(value) {
		parts[i] = strconv.Itoa(int(value[i]))
	}
	return strings.Join(parts, ",")
}

func main() {
	var nilFile *token.File
	for _, call := range []func(){func() { nilFile.End() }, func() { nilFile.String() }} {
		if raised := catch(call); raised == nil {
			log.Fatal("nil file unexpectedly returned")
		} else if _, ok := raised.(runtime.Error); !ok {
			log.Fatalf("nil file panic had type %T", raised)
		}
	}
	var input strings.Builder
	input.WriteString("0 0 -1 0\n")
	rows, wants := []string{"nil"}, []string{"panic panic skip"}
	appendCase := func(file *token.File, base, size, name, line int, offsets []int) {
		end := base + size
		display := fmt.Sprintf("%s(%d-%d)", names[name], base, end)
		if got, text := int(file.End()), file.String(); got != end || text != display {
			log.Fatalf("base=%d size=%d name=%q: got (%d, %q), want (%d, %q)", base, size, names[name], got, text, end, display)
		}
		var pos token.Pos
		raised := catch(func() { pos = file.LineStart(line) })
		var selected string
		switch {
		case line < 1:
			selected = "low"
			if want := fmt.Sprintf("invalid line number %d (should be >= 1)", line); raised != want {
				log.Fatalf("LineStart(%d): panic %v, want %q", line, raised, want)
			}
		case line > len(offsets):
			selected = "high"
			if want := fmt.Sprintf("invalid line number %d (should be < %d)", line, len(offsets)); raised != want {
				log.Fatalf("LineStart(%d): panic %v, want %q", line, raised, want)
			}
		default:
			want := base + offsets[line-1]
			if raised != nil || int(pos) != want {
				log.Fatalf("LineStart(%d), base=%d lines=%v: got (%d, panic %v), want %d", line, base, offsets, pos, raised, want)
			}
			selected = strconv.Itoa(want)
		}
		var row strings.Builder
		fmt.Fprintf(&row, "%d %d %d %d", base, size, name, line)
		for _, offset := range offsets {
			fmt.Fprintf(&row, " %d", offset)
		}
		wire := row.String()
		fmt.Fprintln(&input, wire)
		rows = append(rows, wire)
		wants = append(wants, fmt.Sprintf("%d %s %s", end, encode(display), selected))
	}
	appendCase(new(token.File), 0, 0, 0, 1, nil)
	add := func(base, size, name, line int, offsets []int) {
		file := token.NewFileSet().AddFile(names[name], base, size)
		if !file.SetLines(offsets) {
			log.Fatalf("fixture line table rejected: %v", offsets)
		}
		if size > 1 {
			file.AddLineColumnInfo(1, "adjusted.go", 81, 11)
		}
		appendCase(file, base, size, name, line, offsets)
	}
	for name := range names {
		for _, base := range []int{1, 5, math.MaxInt - 4} {
			for _, offsets := range [][]int{nil, {-1}, {0}, {-2, 0, 2}} {
				for _, line := range []int{math.MinInt, 0, 1, 2, 3, 4, math.MaxInt} {
					add(base, 3, name, line, offsets)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			size := random.IntN(21)
			base := 1 + random.IntN(math.MaxInt-size-1)
			var offsets []int
			for i := range size {
				if random.IntN(3) == 0 {
					offsets = append(offsets, i)
				}
			}
			add(base, size, random.IntN(len(names)), random.IntN(len(offsets)+4)-1, offsets)
		}
	}
	for i, got := range check.LeanRows("godiff-go-token-file-end-display", len(rows), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("case [%s]: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Printf("%d file profiles agreed in Go and Lean (LineStart skips the nil row)\n", len(rows))
}
