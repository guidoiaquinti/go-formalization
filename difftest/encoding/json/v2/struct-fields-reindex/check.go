package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Paths    [][]int
	Expected string
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	paths := [][]int{{0}, {7}, {1, 0}, {4, 2, 9}, {5, 3, 0, 6}}
	render := func(path []int) string {
		tail := "nil"
		if len(path) > 1 {
			var parts []string
			for _, n := range path[1:] {
				parts = append(parts, strconv.Itoa(n))
			}
			tail = strings.Join(parts, ",")
		}
		return fmt.Sprintf("%d:%s", path[0], tail)
	}
	for a := range paths {
		for b := range paths {
			for fallback := -1; fallback < len(paths); fallback++ {
				all := [][]int{paths[a], paths[b]}
				extra := "absent"
				if fallback >= 0 {
					all = append(all, paths[fallback])
					extra = render(paths[fallback])
				}
				rows = append(rows, fixture{all, render(paths[a]) + "|" + render(paths[b]) + "|" + extra})
				fmt.Fprintln(&wire, a, b, fallback)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-struct-fields-reindex", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-struct-fields-reindex-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = gob.NewEncoder(f).Encode(rows)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_STRUCT_FIELDS_REINDEX", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanStructFieldsReindex", "difftest/encoding/json/v2/struct-fields-reindex/testdata/reindex_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
