package main

import (
	"fmt"
	"go/token"
	"log"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var names = []string{"", "first.go", "second.go", "adjusted-first.go", "adjusted-second.go"}

func render(position token.Position) string {
	for i, name := range names {
		if name == position.Filename {
			return fmt.Sprintf("%d,%d,%d,%d", i, position.Offset, position.Line, position.Column)
		}
	}
	log.Fatalf("unexpected filename %q", position.Filename)
	return ""
}

func main() {
	var nilSet *token.FileSet
	if nilSet.File(token.NoPos) != nil || nilSet.PositionFor(token.NoPos, true) != (token.Position{}) || nilSet.Position(token.NoPos) != (token.Position{}) {
		log.Fatal("NoPos unexpectedly consulted a nil file-set receiver")
	}
	var input strings.Builder
	var rows, wants []string
	appendCase := func(base1, size1, base2, size2, cache, removed, pos int) {
		set := token.NewFileSet()
		files := [3]*token.File{nil, set.AddFile(names[1], base1, size1), set.AddFile(names[2], base2, size2)}
		for i := 1; i < len(files); i++ {
			file := files[i]
			if file.Size() >= 3 && !file.SetLines([]int{0, 2}) {
				log.Fatal("line fixture rejected")
			}
			if file.Size() >= 2 {
				file.AddLineColumnInfo(1, names[i+2], 20, 7)
			}
		}
		prime := files[cache]
		if prime != nil && set.File(prime.Pos(0)) != prime {
			log.Fatal("cache prime did not find the requested file")
		}
		if removed != 0 {
			set.RemoveFile(files[removed])
		}
		id, base, size := 0, 0, 0
		switch {
		case removed != 1 && base1 <= pos && pos <= base1+size1:
			id, base, size = 1, base1, size1
		case removed != 2 && base2 <= pos && pos <= base2+size2:
			id, base, size = 2, base2, size2
		}
		var raw, adjusted token.Position
		if id != 0 {
			off := pos - base
			raw = token.Position{Filename: names[id], Offset: off, Line: 1, Column: off + 1}
			if size >= 3 && off >= 2 {
				raw.Line, raw.Column = 2, off-1
			}
			adjusted = raw
			if size >= 2 && off >= 1 {
				adjusted.Filename = names[id+2]
				if raw.Line == 2 {
					adjusted.Line = 21
				} else {
					adjusted.Line, adjusted.Column = 20, 6+off
				}
			}
		}
		row := fmt.Sprintf("%d %d %d %d %d %d %d %d", strconv.IntSize, base1, size1, base2, size2, cache, removed, pos)
		// Check adjusted position first so it observes the primed cache.
		gotAdjusted := set.PositionFor(token.Pos(pos), true)
		gotFile := set.File(token.Pos(pos))
		gotRaw := set.PositionFor(token.Pos(pos), false)
		if gotFile != files[id] || gotRaw != raw || gotAdjusted != adjusted {
			log.Fatalf("case [%s]: got (%p, %+v, %+v), want (%p, %+v, %+v)", row, gotFile, gotRaw, gotAdjusted, files[id], raw, adjusted)
		}
		if gotDefault := set.Position(token.Pos(pos)); gotDefault != adjusted {
			log.Fatalf("case [%s]: Position returned %+v, want %+v", row, gotDefault, adjusted)
		}
		fmt.Fprintln(&input, row)
		rows = append(rows, row)
		wants = append(wants, fmt.Sprintf("%d %s %s %s", id, render(raw), render(adjusted), render(adjusted)))
	}
	for cache := range 3 {
		for removed := range 3 {
			for _, pos := range []int{math.MinInt, -1, 0, 1, 2, 3, 5, 6, 8, 9, 10, 11, 12, 14, math.MaxInt} {
				appendCase(2, 3, 9, 4, cache, removed, pos)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			base1 := 1 + random.IntN(10)
			size1, size2 := random.IntN(11), random.IntN(11)
			base2 := base1 + size1 + 1 + random.IntN(5)
			pos := random.IntN(base2+size2+3) - 1
			appendCase(base1, size1, base2, size2, random.IntN(3), random.IntN(3), pos)
		}
	}
	for i, got := range check.LeanRows("godiff-go-token-file-set-position", len(rows), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("case [%s]: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Printf("%d FileSet.File, FileSet.PositionFor and FileSet.Position profiles agreed in Go and Lean\n", len(rows))
}
