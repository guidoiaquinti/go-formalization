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
	Input, Expected string
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	spaces := []string{"", " ", "\t", "\r\n"}
	values := []string{"true", "false", "null", "[false]"}
	keys := [][2]string{{`"b"`, `"a"`}, {`"a"`, `"b"`}, {`""`, `"😀"`},
		{`"a"`, `"\u0061"`}, {`"a"`, `"a"`}}
	add := func(mode, p, q, x, y, boxed int) {
		first, second := keys[mode][0]+":"+values[x], keys[mode][1]+":"+values[y]
		wrap := func(a, b string) string {
			obj := "{" + spaces[p] + a + "," + spaces[q] + b + " }"
			if boxed == 1 {
				return "[" + obj + "]"
			}
			return obj
		}
		input := wrap(first, second)
		expected := input
		swap := mode == 0 || mode == 2 || mode == 3 || (mode == 4 && values[y] < values[x])
		if swap {
			expected = wrap(second, first)
		}
		rows = append(rows, fixture{input, expected})
		fmt.Fprintln(&wire, mode, p, q, x, y, boxed)
	}
	for mode := range keys {
		for p := range spaces {
			for q := range spaces {
				for x := range values {
					for y := range values {
						for boxed := range 2 {
							add(mode, p, q, x, y, boxed)
						}
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-reorder-objects", len(rows), &wire) {
		row := rows[i]
		var octets []string
		for _, b := range []byte(row.Expected) {
			octets = append(octets, strconv.Itoa(int(b)))
		}
		if got != strings.Join(octets, ",") {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-reorder-objects-*")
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
	if err := os.Setenv("GOLEAN_REORDER_OBJECTS", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/jsontext", "TestGoLeanReorderObjects", "difftest/encoding/json/jsontext/reorder-objects/testdata/reorder_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
