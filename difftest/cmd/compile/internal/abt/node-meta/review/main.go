package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type entry struct {
	Key  int32
	Data uint8
}
type fixture struct {
	Query            int32
	Upper, Inclusive bool
	Entries          []entry
	Want             string
}

func main() {
	const missing = "-2147483648:0"
	tree := []entry{{-2, 1}, {3, 0}, {10, 2}}
	rows := []fixture{
		{7, false, false, nil, fields(fresh(7), "0", missing, "0", "-", "", missing, missing, missing, missing, missing, "-")},
		{7, false, true, []entry{{7, 0}}, fields(fresh(7), "0", "7:0", "1", "true", "7:0", "7:0", "7:0", "7:0", "7:0", "7:0", fresh(7))},
		{3, false, false, tree, fields(fresh(3), "0", "3:0", "2", "false", "-2:1,3:0,10:2", "3:0", "-2:1", "10:2", "-2:1", "10:2", "3:0:2:-2:1:10:2")},
		{4, false, true, tree, fields(fresh(4), "0", "3:0", "2", "false", "-2:1,3:0,10:2", missing, "-2:1", "10:2", "3:0", "10:2", "3:0:2:-2:1:10:2")},
		{2, true, true, []entry{{-2, 1}, {1, 2}, {2, 3}, {9, 4}}, fields(fresh(2), "3", "2:3", "3", "false", "-2:1,1:2,2:3,9:4", "2:3", "-2:1", "9:4", "2:3", "2:3", "2:3:3:1:2:9:4")},
	}
	f, err := os.CreateTemp("", "golean-avl-node-review-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range rows {
		must(enc.Encode(c))
		fmt.Fprint(&input, c.Query, " ", flag(c.Upper), " ", flag(c.Inclusive))
		for _, e := range c.Entries {
			fmt.Fprint(&input, " ", e.Key, " ", e.Data)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	got := check.LeanRows("godiff-compiler-abt-node-meta", len(rows), &input)
	for i, actual := range got {
		if actual != rows[i].Want {
			log.Fatalf("row %d got %q expected %q", i, actual, rows[i].Want)
		}
	}
	mutants := []struct {
		row, field int
		wrong      string
	}{
		{0, 0, "7:0:0:" + missing + ":" + missing},
		{4, 1, "0"},
		{0, 2, "0:0"},
		{4, 3, "2"},
		{1, 4, "false"},
		{2, 5, "3:0,-2:1,10:2"},
		{2, 6, missing},
		{2, 7, "3:0"},
		{2, 8, "3:0"},
		{2, 9, "3:0"},
		{1, 10, missing},
		{4, 11, "2:3:3:" + missing + ":" + missing},
	}
	for i, m := range mutants {
		if strings.Split(got[m.row], "|")[m.field] == m.wrong {
			log.Fatalf("accepted mutant %d", i)
		}
	}
	must(os.Setenv("GOLEAN_COMPILER_ABT_NODE_META", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/abt", "TestGoLeanABTNodeMeta", "difftest/cmd/compile/internal/abt/node-meta/testdata/meta_test.go"))
	must(check.TestInPackage("cmd/compile/internal/abt", "TestGoLeanABTNodeCopies", "difftest/cmd/compile/internal/abt/node-meta/review/testdata/identity_test.go"))
	fmt.Printf("AVL node review: %d pinned Go/Lean observations and %d mutants rejected\n", len(rows), len(mutants))
}

func fresh(key int32) string        { return fmt.Sprintf("%d:0:1:-2147483648:0:-2147483648:0", key) }
func fields(items ...string) string { return strings.Join(items, "|") }
func flag(b bool) int {
	if b {
		return 1
	}
	return 0
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
