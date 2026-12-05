package main

import (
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

func unpack(off, size, adjusted, withLines, altColumn int) (name, line, col int) {
	name = 1
	if withLines == 1 && off >= 0 {
		line, col = 1, off+1
		if off >= 2 {
			line, col = 2, off-1
		}
	}
	if adjusted == 1 && size > 1 && off >= 1 {
		name = 2
		if withLines == 1 {
			line += 19
			if altColumn == 0 {
				col = 0
			} else if line == 20 {
				col = altColumn + off - 1
			}
		}
	}
	return
}

func search(size, target int) int {
	switch {
	case size == 0 || target < -2:
		return -1
	case target < 1:
		return 0
	case target == 1:
		return 1
	case target < 4:
		return 2
	default:
		return 3
	}
}

func run() error {
	var input, goInput strings.Builder
	var rows, wants []string
	appendCase := func(base, size, offset, pos, adjusted, withLines, altColumn int) {
		fix := offset
		if fix < 0 {
			fix = 0
		} else if fix > size {
			fix = size
		}
		off := 0
		switch {
		case pos < math.MinInt+base || pos >= base+size:
			off = size
		case pos > base:
			off = pos - base
		}
		name, line, col := unpack(off, size, adjusted, withLines, altColumn)
		directOffset := fix
		if offset < 0 {
			directOffset = -1
		}
		unpackedName, unpackedLine, unpackedColumn := unpack(directOffset, size, adjusted, withLines, altColumn)

		profile := fmt.Sprintf("%d %d %d %d %d %d %d", base, size, offset, pos, adjusted, withLines, altColumn)
		want := fmt.Sprintf("%d %d %d %d %d %d %d %d %d", fix, name, off, line, col, unpackedName, unpackedLine, unpackedColumn, search(size, offset))
		fmt.Fprintln(&input, strconv.IntSize, profile)
		fmt.Fprintln(&goInput, profile, want)
		rows = append(rows, profile)
		wants = append(wants, want)
	}
	for _, size := range []int{0, 1, 4, 8} {
		for _, offset := range []int{math.MinInt, -1, 0, 1, size, size + 1, math.MaxInt} {
			for _, pos := range []int{math.MinInt, 0, 1, 2, 3, 4, 9, math.MaxInt} {
				for mode := range 8 {
					appendCase(2, size, offset, pos, mode%2, mode/2%2, 5*(mode/4))
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			base, size := 1+random.IntN(10), random.IntN(24)
			appendCase(base, size, random.IntN(size+5)-2, random.IntN(base+size+5)-2,
				random.IntN(2), random.IntN(2), random.IntN(4)*3)
		}
	}
	for i, got := range check.LeanRows("godiff-go-token-file-position-private", len(rows), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("case [%s]: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	temp, err := os.MkdirTemp("", "golean-file-position-private-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	data := filepath.Join(temp, "cases")
	if err := os.WriteFile(data, []byte(goInput.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_FILE_POSITION_PRIVATE", data); err != nil {
		return err
	}
	const fixture = "difftest/go/token/file-position-private/testdata/position_test.go"
	if err := check.TestInPackage("go/token", "TestGoLeanFilePositionPrivate", fixture); err != nil {
		return err
	}
	fmt.Printf("%d private file position profiles agreed in Go and Lean\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
