package main

import (
	"flag"
	"fmt"
	"go/token"
	"log"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func contract() bool {
	file := token.NewFileSet().AddFile("fixture.go", 1, 4)
	got := file.Offset(token.Pos(math.MinInt))
	fmt.Printf("File.Offset(%d), base 1, size 4: got %d, want 0 for a position before the file\n", math.MinInt, got)
	return got == 0
}

func wantPosition(base, size, offset int) int {
	switch {
	case offset <= 0:
		return base
	case offset >= size:
		return base + size
	default:
		return base + offset
	}
}

func wantOffset(base, size, position int) int {
	switch {
	case position < math.MinInt+base:
		// The pinned subtraction wraps above a registered file's size.
		return size
	case position <= base:
		return 0
	case position >= base+size:
		return size
	default:
		return position - base
	}
}

func main() {
	contractMode := flag.Bool("contract", false, "check the documented before-file behavior without Lean")
	flag.Parse()
	if *contractMode {
		if !contract() {
			log.Fatal("out-of-file offset disagreed with the documented result")
		}
		return
	}

	var input strings.Builder
	var rows, expected []string
	appendCase := func(file *token.File, base, size, offset, position int) {
		wantPos := wantPosition(base, size, offset)
		wantOff := wantOffset(base, size, position)
		gotPos, gotOff := file.Pos(offset), file.Offset(token.Pos(position))
		if int(gotPos) != wantPos || gotOff != wantOff {
			log.Fatalf("base=%d size=%d offset=%d position=%d: Go returned (%d, %d), want (%d, %d)", base, size, offset, position, gotPos, gotOff, wantPos, wantOff)
		}
		if roundTrip := file.Offset(gotPos); roundTrip != wantPos-base {
			log.Fatalf("base=%d size=%d: offset of returned position %d was %d", base, size, gotPos, roundTrip)
		}
		row := fmt.Sprintf("%d %d %d %d %d", strconv.IntSize, base, size, offset, position)
		fmt.Fprintln(&input, row)
		rows = append(rows, row)
		expected = append(expected, fmt.Sprintf("%d %d", wantPos, wantOff))
	}
	appendCase(new(token.File), 0, 0, math.MinInt, math.MaxInt)
	for _, f := range [][2]int{{1, 0}, {1, 4}, {12, 4}, {math.MaxInt - 2, 1}} {
		base, size := f[0], f[1]
		file := token.NewFileSet().AddFile("fixture.go", base, size)
		for _, offset := range []int{math.MinInt, -1, 0, 1, size, size + 1, math.MaxInt} {
			for _, position := range []int{math.MinInt, math.MinInt + base - 1, math.MinInt + base, -1, 0, base - 1, base, base + size, base + size + 1, math.MaxInt} {
				appendCase(file, base, size, offset, position)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			size := random.IntN(1 << 20)
			base := 1 + random.IntN(math.MaxInt-size-1)
			file := token.NewFileSet().AddFile("fixture.go", base, size)
			offset := int(random.Uint64())
			position := int(random.Uint64())
			if random.IntN(2) == 1 {
				offset = random.IntN(size + 1)
				position = base + random.IntN(size+1)
			}
			appendCase(file, base, size, offset, position)
		}
	}
	for i, got := range check.LeanRows("godiff-go-token-file-pos-offset", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("case [%s]: Lean returned %q, want %q", rows[i], got, expected[i])
		}
	}
	fmt.Printf("%d File.Pos and File.Offset profiles agreed in Go and Lean\n", len(expected))
}
