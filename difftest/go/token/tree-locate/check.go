package main

import (
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input, goInput strings.Builder
	var rows, wants []string
	appendCase := func(base, size, present, shift, start, end int) {
		sign := 0
		if end < shift+10 {
			sign = -1
		} else if start > shift+12 {
			sign = 1
		}
		found, parent, field := 0, 0, 0
		if present == 1 {
			switch {
			case sign == 0:
				found = 1
			case sign < 0 && end >= shift+1 && start <= shift+4:
				found, parent, field = 2, 1, 1
			case sign > 0 && end >= shift+20 && start <= shift+30:
				found, parent, field = 3, 1, 2
			case sign < 0 && end < shift+1:
				parent, field = 2, 1
			case sign < 0:
				parent, field = 2, 2
			case end < shift+20:
				parent, field = 3, 1
			default:
				parent, field = 3, 2
			}
		}
		row := fmt.Sprintf("%d %d %d %d %d %d", base, size, present, shift, start, end)
		want := fmt.Sprintf("%d %d %d %d %d %d", base, base+size, sign, found, parent, field)
		fmt.Fprintln(&input, row)
		fmt.Fprintln(&goInput, row, want)
		rows = append(rows, row)
		wants = append(wants, want)
	}
	for present := range 2 {
		for _, start := range []int{math.MinInt, 0, 1, 4, 5, 9, 10, 12, 13, 19, 20, 30, 31, math.MaxInt} {
			for _, end := range []int{start, max(start, 15), math.MaxInt} {
				appendCase(math.MaxInt-10, 9, present, 0, start, end)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			size := random.IntN(1 << 20)
			base := random.IntN(math.MaxInt - size)
			shift := random.IntN(101) - 50
			start := shift + random.IntN(35) - 2
			appendCase(base, size, random.IntN(2), shift, start, start+random.IntN(8))
		}
	}
	for i, got := range check.LeanRows("godiff-go-token-tree-locate", len(rows), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("case [%s]: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	temp, err := os.MkdirTemp("", "golean-tree-locate-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	data := filepath.Join(temp, "cases")
	if err := os.WriteFile(data, []byte(goInput.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_TREE_LOCATE", data); err != nil {
		return err
	}
	const fixture = "difftest/go/token/tree-locate/testdata/locate_test.go"
	if err := check.TestInPackage("go/token", "TestGoLeanTreeLocate", fixture); err != nil {
		return err
	}
	fmt.Printf("%d File.key, compareKey and tree.locate profiles agreed in Go and Lean\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
