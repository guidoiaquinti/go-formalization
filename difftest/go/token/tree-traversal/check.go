package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input, goInput strings.Builder
	var rows, wants []string
	appendCase := func(mask, current, located, parent, left, kind, stop int, ordered []int) {
		next := func(id int) int {
			if id == 0 {
				return 0
			}
			for _, value := range ordered {
				if value > id {
					return value
				}
			}
			return 0
		}
		after := next(located)
		if located == 0 && parent != 0 {
			if left == 1 {
				after = parent
			} else {
				after = next(parent)
			}
		}
		var visits []string
		if kind == 0 {
			for i, value := range ordered {
				visits = append(visits, strconv.Itoa(value))
				if i == stop {
					break
				}
			}
		}
		row := fmt.Sprintf("%d %d %d %d %d %d %d", mask, current, located, parent, left, kind, stop)
		want := fmt.Sprintf("%d %d [%s]", next(current), after, strings.Join(visits, ","))
		fmt.Fprintln(&input, row)
		fmt.Fprintf(&goInput, "%s|%s\n", row, want)
		rows = append(rows, row)
		wants = append(wants, want)
	}
	for mask := range 16 {
		has := func(id int) bool { return id%2 == 0 || mask&(1<<(id/2)) != 0 }
		var ordered []int
		for id := 1; id <= 7; id++ {
			if has(id) {
				ordered = append(ordered, id)
			}
		}
		for stop := -1; stop < len(ordered); stop++ {
			for _, current := range ordered {
				for _, link := range [][3]int{{4, 0, 0}, {2, 4, 1}, {6, 4, 0}, {1, 2, 1}, {3, 2, 0}, {5, 6, 1}, {7, 6, 0}} {
					id, parent, left := link[0], link[1], link[2]
					if !has(id) {
						id = 0
					}
					appendCase(mask, current, id, parent, left, 0, stop, ordered)
				}
			}
		}
	}
	appendCase(0, 0, 0, 0, 0, 1, -1, nil)
	appendCase(0, 4, 4, 0, 0, 2, -1, []int{2, 4, 6})
	for i, got := range check.LeanRows("godiff-go-token-tree-traversal", len(rows), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("case [%s]: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	temp, err := os.MkdirTemp("", "golean-tree-traversal-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	data := filepath.Join(temp, "cases")
	if err := os.WriteFile(data, []byte(goInput.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_TREE_TRAVERSAL", data); err != nil {
		return err
	}
	const fixture = "difftest/go/token/tree-traversal/testdata/traversal_test.go"
	if err := check.TestInPackage("go/token", "TestGoLeanTreeTraversal", fixture); err != nil {
		return err
	}
	fmt.Printf("%d deterministic tree traversal profiles agreed in Go and Lean\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
