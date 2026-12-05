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
	appendCase := func(hasLeft int, left int32, hasRight int, right int32, hasChild int) {
		l, r := int64(-1), int64(-1)
		if hasLeft == 1 {
			l = int64(left)
		}
		if hasRight == 1 {
			r = int64(right)
		}
		row := fmt.Sprintf("%d %d %d %d %d", hasLeft, left, hasRight, right, hasChild)
		want := fmt.Sprintf("%d %d %d %d %d %d %d %d %d %d",
			l, r, int32(1+max(l, r)), int32(r-l),
			4*hasChild, 3*hasRight, hasChild, 2*hasLeft, 4*hasChild, hasChild)
		fmt.Fprintln(&input, row)
		fmt.Fprintln(&goInput, row, want)
		rows = append(rows, row)
		wants = append(wants, want)
	}
	for mask := range 8 {
		for _, left := range []int32{math.MinInt32, -1, 0, 1, math.MaxInt32} {
			for _, right := range []int32{math.MinInt32, -1, 0, 1, math.MaxInt32} {
				appendCase(mask%2, left, mask/2%2, right, mask/4)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			mask := random.IntN(8)
			appendCase(mask%2, int32(random.Uint32()), mask/2%2, int32(random.Uint32()), mask/4)
		}
	}
	for i, got := range check.LeanRows("godiff-go-token-tree-node-state", len(rows), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("case [%s]: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	temp, err := os.MkdirTemp("", "golean-tree-node-state-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	data := filepath.Join(temp, "cases")
	if err := os.WriteFile(data, []byte(goInput.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_TREE_NODE_STATE", data); err != nil {
		return err
	}
	const fixture = "difftest/go/token/tree-node-state/testdata/node_test.go"
	if err := check.TestInPackage("go/token", "TestGoLeanTreeNodeState", fixture); err != nil {
		return err
	}
	fmt.Printf("%d AVL node-helper profiles agreed in Go and Lean\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
