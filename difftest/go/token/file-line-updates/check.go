package main

import (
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

func same(a, b []int) bool {
	return (a == nil) == (b == nil) && slices.Equal(a, b)
}

func boolTag(v bool) int {
	if v {
		return 1
	}
	return 0
}

func main() {
	var input strings.Builder
	var rows, wants []string
	appendCase := func(size, offset int, old, proposed []int) {
		addFile := token.NewFileSet().AddFile("add.go", -1, size)
		setFile := token.NewFileSet().AddFile("set.go", -1, size)
		if !addFile.SetLines(slices.Clone(old)) || !setFile.SetLines(slices.Clone(old)) {
			log.Fatalf("invalid initial line table %v for size %d", old, size)
		}
		added := old
		if offset < size && (len(old) == 0 || offset > old[len(old)-1]) {
			added = append(slices.Clone(old), offset)
		}
		addFile.AddLine(offset)
		if got := addFile.Lines(); !same(got, added) {
			log.Fatalf("AddLine(%d), size %d, old %s: got %s, want %s", offset, size, show(old), show(got), show(added))
		}
		installed := proposed
		valid := len(proposed) == 0 || proposed[len(proposed)-1] < size
		for i := 1; i < len(proposed); i++ {
			valid = valid && proposed[i-1] < proposed[i]
		}
		if !valid {
			installed = old
		}
		ok := setFile.SetLines(proposed)
		got := setFile.Lines()
		if ok != valid || !same(got, installed) {
			log.Fatalf("SetLines(%s), size %d, old %s: got %t/%s, want %t/%s", show(proposed), size, show(old), ok, show(got), valid, show(installed))
		}
		if ok && len(proposed) > 0 && &got[0] != &proposed[0] {
			log.Fatal("SetLines did not preserve the accepted table's backing array")
		}

		var row strings.Builder
		fmt.Fprintf(&row, "%d %d %d %d %d", size, offset, boolTag(old != nil), len(old), boolTag(proposed != nil))
		for _, xs := range [][]int{old, proposed} {
			for _, value := range xs {
				fmt.Fprintf(&row, " %d", value)
			}
		}
		wire := row.String()
		fmt.Fprintln(&input, wire)
		rows = append(rows, wire)
		wants = append(wants, fmt.Sprintf("%s %t %s", show(added), valid, show(installed)))
	}

	for _, old := range [][]int{nil, {}, {-2}, {0, 3}} {
		for _, proposed := range [][]int{nil, {}, {-3, 0}, {0, 4}, {0, 5}, {5, 0}, {1, 1}} {
			for _, offset := range []int{math.MinInt, -2, -1, 0, 3, 4, 5, math.MaxInt} {
				appendCase(5, offset, old, proposed)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			size := 1 + random.IntN(32)
			var old []int
			for i := range size {
				if random.IntN(5) == 0 {
					old = append(old, i)
				}
			}
			proposed := make([]int, random.IntN(6))
			for i := range proposed {
				proposed[i] = random.IntN(size+3) - 1
			}
			appendCase(size, random.IntN(size+4)-2, old, proposed)
		}
	}
	for i, got := range check.LeanRows("godiff-go-token-file-line-updates", len(rows), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("case [%s]: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Printf("%d File.AddLine and File.SetLines profiles agreed in Go and Lean\n", len(rows))
}
