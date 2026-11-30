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
	Object, Kind, Methods, Selected int
	Args                            []int
	Want                            string
}

func list(v []int) string {
	s := make([]string, len(v))
	for i, x := range v {
		s[i] = strconv.Itoa(x)
	}
	return strings.Join(s, ",")
}

func oracle(c fixture) string {
	if len(c.Args) == 0 {
		return fmt.Sprintf("0|%d:%d:%d:%d:-:-:%d||-", c.Object, c.Object, c.Kind, c.Kind, c.Methods)
	}
	ids, indices := make([]int, len(c.Args)), make([]int, len(c.Args))
	for i := range ids {
		ids[i], indices[i] = i+1, i
	}
	return fmt.Sprintf("0|%d:%d:4:4:%s:-:%d|%s|%d:%d:5:5:%s:%s:%d:%d",
		c.Object, c.Object, list(ids), c.Methods, list(indices), c.Object, c.Object, list(ids), list(c.Args), c.Methods, c.Args[c.Selected])
}

func main() {
	f, err := os.CreateTemp("", "golean-named-metadata-*.gob")
	must(err)
	defer os.Remove(f.Name())
	buf := bufio.NewWriter(f)
	enc := gob.NewEncoder(buf)
	var rows []fixture
	for object := 1; object <= 2; object++ {
		for methods := range 3 {
			for kind := 1; kind <= 3; kind++ {
				rows = append(rows, fixture{Object: object, Kind: kind, Methods: methods})
			}
			for count := 1; count <= 3; count++ {
				for code := range 1 << count {
					args := make([]int, count)
					for i := range args {
						args[i] = 1 + (code >> i & 1)
					}
					for selected := range count {
						rows = append(rows, fixture{object, 4, methods, selected, args, ""})
					}
				}
			}
		}
	}
	var input bytes.Buffer
	for i := range rows {
		c := &rows[i]
		c.Want = oracle(*c)
		must(enc.Encode(*c))
		fmt.Fprint(&input, c.Object, " ", c.Kind, " ", c.Methods, " ", c.Selected)
		for _, v := range c.Args {
			fmt.Fprint(&input, " ", v)
		}
		fmt.Fprintln(&input)
	}
	for i, got := range check.LeanRows("godiff-go-types-named-metadata", len(rows), &input) {
		if got != rows[i].Want {
			log.Fatalf("row %+v yielded %q", rows[i], got)
		}
	}
	fmt.Printf("%d exhaustive named metadata fixtures\n", len(rows))
	must(buf.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_NAMED_METADATA", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanNamedMetadata", "difftest/go/types/named-meta/testdata/named_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
