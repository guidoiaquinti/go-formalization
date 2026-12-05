package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func expected(op int, fixture [3]int) string {
	var inserted []int
	outcome := "ok"
	for _, id := range fixture {
		if id == 0 {
			continue
		}
		already := false
		for _, prev := range inserted {
			if prev == id || prev == 2 && id == 4 {
				already = true
				if op == 1 {
					outcome = "occupied"
				} else if prev != id {
					outcome = "overlap"
				}
			}
		}
		if outcome != "ok" {
			break
		}
		if !already {
			inserted = append(inserted, id)
		}
	}

	switch len(inserted) {
	case 0:
		return outcome + " 0 []"
	case 1:
		a := inserted[0]
		return fmt.Sprintf("%s %d [%d:0,0,0,0,0]", outcome, a, a)
	case 2:
		a, b := inserted[0], inserted[1]
		if a < b {
			return fmt.Sprintf("%s %d [%d:0,%d,0,1,1;%d:0,0,%d,0,0]", outcome, a, a, b, b, a)
		}
		return fmt.Sprintf("%s %d [%d:0,0,%d,0,0;%d:%d,0,0,1,-1]", outcome, a, b, a, a, b)
	default:
		return outcome + " 2 [1:0,0,2,0,0;2:1,3,0,1,0;3:0,0,2,0,0]"
	}
}

func run() error {
	var input, goInput strings.Builder
	var rows, wants []string
	appendCase := func(op int, fixture [3]int) {
		row := fmt.Sprintf("%d %d %d %d", op, fixture[0], fixture[1], fixture[2])
		want := expected(op, fixture)
		fmt.Fprintln(&input, row)
		fmt.Fprintf(&goInput, "%s|%s\n", row, want)
		rows = append(rows, row)
		wants = append(wants, want)
	}
	for op := range 3 {
		for a := 1; a <= 3; a++ {
			appendCase(op, [3]int{a})
			for b := 1; b <= 3; b++ {
				if b == a {
					continue
				}
				appendCase(op, [3]int{a, b})
				appendCase(op, [3]int{a, b, 6 - a - b})
			}
		}
		if op != 2 {
			appendCase(op, [3]int{1, 1, 2})
			appendCase(op, [3]int{2, 4, 3})
		}
	}
	for i, got := range check.LeanRows("godiff-go-token-tree-insertion", len(rows), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("case [%s]: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	temp, err := os.MkdirTemp("", "golean-tree-insertion-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	data := filepath.Join(temp, "cases")
	if err := os.WriteFile(data, []byte(goInput.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_TREE_INSERTION", data); err != nil {
		return err
	}
	const fixture = "difftest/go/token/tree-insertion/testdata/insertion_test.go"
	if err := check.TestInPackage("go/token", "TestGoLeanTreeInsertion", fixture); err != nil {
		return err
	}
	fmt.Printf("%d deterministic tree insertion and rebalance profiles agreed in Go and Lean\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
