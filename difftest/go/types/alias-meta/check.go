package main

import (
	"bufio"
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
	Object, Kind, Selected int
	Args                   []int
	Want                   string
}

func list(values []int) string {
	parts := make([]string, len(values))
	for i, x := range values {
		parts[i] = strconv.Itoa(x)
	}
	return strings.Join(parts, ",")
}

func oracle(c fixture) string {
	if len(c.Args) == 0 {
		return fmt.Sprintf("%d:%d:%d:1:-:-||-", c.Object, c.Object, c.Kind)
	}
	ids, indices := make([]int, len(c.Args)), make([]int, len(c.Args))
	for i := range ids {
		ids[i], indices[i] = i+1, i
	}
	return fmt.Sprintf("%d:%d:4:4:%s:-|%s|%d:%d:5:5:%s:%s:%d",
		c.Object, c.Object, list(ids), list(indices), c.Object, c.Object, list(ids), list(c.Args), c.Args[c.Selected])
}

func main() {
	f, err := os.CreateTemp("", "golean-alias-metadata-*.gob")
	must(err)
	defer os.Remove(f.Name())
	buf := bufio.NewWriter(f)
	enc := gob.NewEncoder(buf)
	var rows []fixture
	for object := 1; object <= 3; object++ {
		for kind := 1; kind <= 3; kind++ {
			rows = append(rows, fixture{Object: object, Kind: kind})
		}
		codes := 1
		for count := 1; count <= 4; count++ {
			codes *= 3
			for code := range codes {
				args := make([]int, count)
				for i, packed := 0, code; i < count; i, packed = i+1, packed/3 {
					args[i] = packed%3 + 1
				}
				for selected := range count {
					rows = append(rows, fixture{Object: object, Kind: 4, Selected: selected, Args: args})
				}
			}
		}
	}
	var input bytes.Buffer
	for i := range rows {
		c := &rows[i]
		c.Want = oracle(*c)
		must(enc.Encode(*c))
		fmt.Fprint(&input, c.Object, " ", c.Kind, " ", c.Selected)
		for _, v := range c.Args {
			fmt.Fprint(&input, " ", v)
		}
		fmt.Fprintln(&input)
	}
	for i, got := range check.LeanRows("godiff-go-types-alias-metadata", len(rows), &input) {
		if got != rows[i].Want {
			log.Fatalf("row %+v yielded %q", rows[i], got)
		}
	}
	fmt.Printf("%d exact alias metadata rows\n", len(rows))
	must(buf.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_ALIAS_METADATA", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanAliasMetadata", "difftest/go/types/alias-meta/testdata/alias_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
