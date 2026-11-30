package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mask, Index, Package, Name, Fold int
	Want                             string
}

func (c fixture) expected() string {
	names := []string{"A", "a", "K", "k", "_", "missing", "K", "B"}
	folds := []int{0, 0, 1, 1, 2, 3, 1, 4}
	paths := []string{"<nil>", "alpha", "alpha", "beta", ""}
	entries := []struct {
		pkg, name int
		exported  bool
	}{
		{1, 0, true}, {0, 1, false}, {1, 1, false}, {3, 1, false}, {3, 2, true}, {3, 3, false}, {4, 4, false},
	}
	var selected []int
	first := "-1:0"
	for i, m := range entries {
		if c.Mask&(1<<i) == 0 {
			continue
		}
		if first == "-1:0" && c.Name != 4 && ((c.Fold != 0 && folds[m.name] == folds[c.Name]) ||
			(names[m.name] == names[c.Name] && (m.exported || paths[m.pkg] == paths[c.Package]))) {
			first = fmt.Sprintf("%d:%d", len(selected), i+1)
		}
		selected = append(selected, i+1)
	}
	at := "panic"
	if c.Index >= 0 && c.Index < len(selected) {
		at = strconv.Itoa(selected[c.Index])
	}
	return fmt.Sprintf("%d|%s|%s|%s", len(selected), at, first, first)
}

func main() {
	f, err := os.CreateTemp("", "golean-type-set-methods-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	count := 0
	for start := 0; start < 128; start += 8 {
		var input bytes.Buffer
		var wants []string
		for mask := start; mask < start+8; mask++ {
			for index := -1; index <= 6; index++ {
				for pkg := range 5 {
					for name := range 8 {
						for fold := range 2 {
							c := fixture{Mask: mask, Index: index, Package: pkg, Name: name, Fold: fold}
							c.Want = c.expected()
							wants = append(wants, c.Want)
							must(enc.Encode(c))
							fmt.Fprintln(&input, mask, index, pkg, name, fold)
						}
					}
				}
			}
		}
		for i, got := range check.LeanRows("godiff-go-types-type-set-methods", len(wants), &input) {
			if got != wants[i] {
				log.Fatalf("row %d: got %q, want %q", count+i, got, wants[i])
			}
		}
		count += len(wants)
	}
	must(writer.Flush())
	must(f.Close())
	fmt.Printf("%d exhaustive Lean type-set method receipts\n", count)
	must(os.Setenv("GOLEAN_TYPE_SET_METHODS", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanTypeSetMethods", "difftest/go/types/type-set-methods/testdata/methods_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
