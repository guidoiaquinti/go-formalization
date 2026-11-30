package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Kind, Identity, Wanted, Dir int
	Want                        string
}

func oracle(c fixture) string {
	list := []string{strconv.FormatBool(c.Kind >= 0 && c.Kind == c.Wanted)}
	if c.Kind < 0 {
		for range 9 {
			list = append(list, "-")
		}
	} else {
		signed := slices.Contains([]int{1, 3, 5, 7, 9}, c.Kind)
		unsigned := slices.Contains([]int{2, 4, 6, 8, 10, 11}, c.Kind)
		float := slices.Contains([]int{14, 15}, c.Kind)
		complex := slices.Contains([]int{12, 13}, c.Kind)
		boolean := c.Kind == 16
		list = append(list, strconv.Itoa(c.Kind))
		values := []bool{boolean, signed || unsigned || c.Identity == 1 || c.Identity == 2, signed, unsigned,
			float || c.Identity == 3, complex || c.Identity == 4,
			boolean || signed || unsigned || float || complex, c.Kind == 11}
		for _, v := range values {
			list = append(list, strconv.FormatBool(v))
		}
	}
	return strings.Join(append(list, strconv.FormatBool(c.Dir == 1 || c.Dir == 3), strconv.FormatBool(c.Dir == 2 || c.Dir == 3)), "|")
}

func main() {
	f, err := os.CreateTemp("", "compiler-type-kinds-*")
	must(err)
	defer os.Remove(f.Name())
	defer f.Close()
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	var total int
	compare := func(kind, identity int) {
		var input bytes.Buffer
		rows := make([]fixture, 0, 1024)
		for wanted := range 256 {
			for dir := range 4 {
				c := fixture{Kind: kind, Identity: identity, Wanted: wanted, Dir: dir}
				c.Want = oracle(c)
				fmt.Fprintln(&input, c.Kind, c.Identity, c.Wanted, c.Dir)
				rows = append(rows, c)
			}
		}
		for i, got := range check.LeanRows("godiff-compiler-type-kinds", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("row %+v: Lean %q oracle %q", rows[i], got, rows[i].Want)
			}
			must(enc.Encode(rows[i]))
		}
		total += len(rows)
	}
	for kind := -1; kind <= 36; kind++ {
		compare(kind, 0)
	}
	for identity := 1; identity <= 4; identity++ {
		compare(29, identity)
	}
	fmt.Printf("%d exhaustive Lean observations matched independent categories\n", total)
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_TYPE_KINDS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/types", "TestGoLeanCompilerTypeKinds", "difftest/cmd/compile/internal/types/kinds/testdata/kinds_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
