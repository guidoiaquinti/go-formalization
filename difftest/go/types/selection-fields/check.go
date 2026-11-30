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
	Present, Indirect, HasIndex bool
	Kind, Recv, Obj             int
	Path                        []int
	Want                        string
}

func (c fixture) render() string {
	if !c.Present {
		return "panic|panic|panic|panic|panic"
	}
	path := "nil"
	if c.HasIndex {
		fields := make([]string, len(c.Path))
		for i, x := range c.Path {
			fields[i] = strconv.Itoa(x)
		}
		path = "[" + strings.Join(fields, ",") + "]"
	}
	return fmt.Sprintf("%d|%d|%d|%s|%t", c.Kind, c.Recv, c.Obj, path, c.Indirect)
}

func flag(value bool) int {
	if value {
		return 1
	}
	return 0
}

func main() {
	file, err := os.CreateTemp("", "golean-selection-fields-*.gob")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	var wants []string
	add := func(c fixture) {
		c.Want = c.render()
		wants = append(wants, c.Want)
		must(enc.Encode(c))
		if !c.Present {
			fmt.Fprintln(&input, 0)
			return
		}
		fmt.Fprint(&input, 1, " ", c.Kind, " ", c.Recv, " ", c.Obj, " ", flag(c.Indirect), " ", flag(c.HasIndex))
		for _, i := range c.Path {
			fmt.Fprint(&input, " ", i)
		}
		fmt.Fprintln(&input)
	}
	add(fixture{})
	for _, kind := range []int{-1, 0, 1, 2, 3} {
		for recv := range 3 {
			for obj := range 3 {
				for _, path := range [][]int{nil, {}, {0}, {2, 0, 1}, {-1, 2147483647}} {
					for _, indirect := range []bool{false, true} {
						add(fixture{Present: true, Indirect: indirect, HasIndex: path != nil,
							Kind: kind, Recv: recv, Obj: obj, Path: path})
					}
				}
			}
		}
	}
	must(file.Close())
	for i, got := range check.LeanRows("godiff-go-types-selection-fields", len(wants), &input) {
		if got != wants[i] {
			log.Fatalf("selection row %d: Lean = %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d exhaustive Lean selection-field fixtures\n", len(wants))
	must(os.Setenv("GOLEAN_TYPES_SELECTION_FIELDS", file.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanSelectionFields", "difftest/go/types/selection-fields/testdata/selection_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
