package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func expected(op, side, mask, variant int) string {
	root, l, r, up := 1, 0, 0, 0
	if side == 1 {
		root, l, up = 6, 1, 6
	}
	if side == 2 {
		root, r, up = 6, 1, 6
	}
	fresh := 7
	if variant == 1 {
		fresh = 0
	}
	if op == 0 {
		return fmt.Sprintf("%d 0", fresh)
	}
	replace := func(id int) {
		switch side {
		case 0:
			root = id
		case 1:
			l = id
		case 2:
			r = id
		}
	}
	if op == 1 {
		if variant == 2 {
			return "corrupt tree"
		}
		replace(fresh)
		if fresh == 0 {
			up = 0
		}
		return fmt.Sprintf("%d %d %d %d", root, l, r, up)
	}
	a, b, c := 3*(mask%2), 4*(mask/2%2), 5*(mask/4)
	h := func(id int) int {
		if id == 0 {
			return -1
		}
		return 0
	}
	replace(2)
	midParent := 2
	if b != 0 {
		midParent = 1
	}
	left, right, yLeft, yRight := a, b, 1, c
	leftHeight, rightHeight := h(a), h(b)
	if op == 3 {
		left, right, yLeft, yRight = b, c, a, 1
		leftHeight, rightHeight = h(b), h(c)
	}
	xHeight := 1 + max(leftHeight, rightHeight)
	yl, yr := xHeight, h(c)
	if op == 3 {
		yl, yr = h(a), xHeight
	}
	return fmt.Sprintf("%d %d %d %d %d %d %d %d %d %d %d %d %d %d %d",
		2, root, l, r, 2, left, right, xHeight, rightHeight-leftHeight,
		up, yLeft, yRight, 1+max(yl, yr), yr-yl, midParent)
}

func run() error {
	var input, goInput strings.Builder
	var rows, wants []string
	for op := range 4 {
		for side := range 3 {
			for mask := range 8 {
				variants := 1
				if op == 0 {
					variants = 2
				}
				if op == 1 {
					variants = 3
				}
				for variant := range variants {
					row := fmt.Sprintf("%d %d %d %d", op, side, mask, variant)
					want := expected(op, side, mask, variant)
					fmt.Fprintln(&input, row)
					fmt.Fprintf(&goInput, "%s|%s\n", row, want)
					rows = append(rows, row)
					wants = append(wants, want)
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-go-token-tree-rotations", len(rows), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("case [%s]: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	temp, err := os.MkdirTemp("", "golean-tree-rotations-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	data := filepath.Join(temp, "cases")
	if err := os.WriteFile(data, []byte(goInput.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_TREE_ROTATIONS", data); err != nil {
		return err
	}
	const fixture = "difftest/go/token/tree-rotations/testdata/rotate_test.go"
	if err := check.TestInPackage("go/token", "TestGoLeanTreeRotations", fixture); err != nil {
		return err
	}
	fmt.Printf("%d deterministic tree root, replacement, and rotation profiles agreed in Go and Lean\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
