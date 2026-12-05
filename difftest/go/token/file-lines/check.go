package main

import (
	"fmt"
	"go/token"
	"log"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var input strings.Builder
	var rows, wants []string
	appendCase := func(file *token.File, expected []int) {
		count, lines := file.LineCount(), file.Lines()
		if count != len(expected) || (lines == nil) != (expected == nil) ||
			cap(lines) != cap(expected) || !slices.Equal(lines, expected) {
			log.Fatalf("LineCount=%d Lines=%v (nil=%t cap=%d), want %d %v (nil=%t cap=%d)",
				count, lines, lines == nil, cap(lines), len(expected), expected, expected == nil, cap(expected))
		}
		if len(expected) > 0 && &lines[0] != &expected[0] {
			log.Fatal("Lines did not preserve the stored backing array")
		}
		var row, want string
		if expected == nil {
			row, want = "0 0", "0 nil"
		} else {
			parts := make([]string, len(expected))
			for i, offset := range expected {
				parts[i] = strconv.Itoa(offset)
			}
			row = strings.TrimSpace(fmt.Sprintf("1 %d %s", cap(expected), strings.Join(parts, " ")))
			want = fmt.Sprintf("%d %d [%s]", len(expected), cap(expected), strings.Join(parts, ","))
		}
		fmt.Fprintln(&input, row)
		rows = append(rows, row)
		wants = append(wants, want)
	}

	appendCase(new(token.File), nil)
	file := token.NewFileSet().AddFile("fixture.go", -1, 200)
	// The AddFile default has one line at offset zero, before any caller table.
	if count, lines := file.LineCount(), file.Lines(); count != 1 || !slices.Equal(lines, []int{0}) {
		log.Fatalf("initial line table = (%d, %v), want (1, [0])", count, lines)
	}
	for _, lines := range [][]int{nil, {}, make([]int, 0, 3), {0}, {0, 37, 199}} {
		if !file.SetLines(lines) {
			log.Fatalf("fixture line table rejected: %v", lines)
		}
		appendCase(file, lines)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			n := random.IntN(13)
			lines := make([]int, n, n+random.IntN(5))
			offset := random.IntN(10)
			for i := range lines {
				lines[i] = offset
				offset += 1 + random.IntN(15)
			}
			if !file.SetLines(lines) {
				log.Fatalf("fixture line table rejected: %v", lines)
			}
			appendCase(file, lines)
		}
	}
	for i, got := range check.LeanRows("godiff-go-token-file-lines", len(rows), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("case [%s]: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Printf("%d LineCount and Lines profiles agreed in Go and Lean\n", len(rows))
}
