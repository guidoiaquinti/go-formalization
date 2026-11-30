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
	Top, Comparable, Methods, Stop int
	Codes                          []int
	Want                           string
}

func (f fixture) expected() string {
	terms := f.Top == 0 && len(f.Codes) > 0
	empty := f.Top == 0 && !terms
	isMethodSet := f.Top != 0 && f.Comparable == 0
	var termIDs, types []string
	length := 1
	if !terms {
		termIDs = []string{"0"}
		types = []string{"0/0"}
	} else {
		length = len(f.Codes)
		for i, code := range f.Codes {
			original := code%4 + 1
			underlying := []int{1, 1, 3, 1, 1, 2, 3, 2}[code]
			termIDs = append(termIDs, strconv.Itoa(i+1))
			types = append(types, fmt.Sprintf("%d/%d", original, underlying))
		}
	}
	lengthSeen := min(length, f.Stop+1)
	is := fmt.Sprintf("%t:%s", f.Stop >= length, strings.Join(termIDs[:lengthSeen], ","))
	all := fmt.Sprintf("%t:%s", f.Stop >= length, strings.Join(types[:lengthSeen], ","))
	return fmt.Sprintf("%t|%t|%t|%t|%s|%s|%s|%s", empty, isMethodSet, isMethodSet && f.Methods == 0, terms, is, all, is, all)
}

func main() {
	f, err := os.CreateTemp("", "golean-type-set-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	var wants []string
	add := func(c fixture) {
		c.Want = c.expected()
		wants = append(wants, c.Want)
		must(enc.Encode(c))
		fmt.Fprint(&input, c.Top, " ", c.Comparable, " ", c.Methods, " ", c.Stop)
		for _, code := range c.Codes {
			fmt.Fprint(&input, " ", code)
		}
		fmt.Fprintln(&input)
	}
	for methods := range 3 {
		for stop := range 5 {
			add(fixture{Methods: methods, Stop: stop})
			for comparable := range 2 {
				add(fixture{Top: 1, Comparable: comparable, Methods: methods, Stop: stop})
			}
			for a := range 8 {
				add(fixture{Methods: methods, Stop: stop, Codes: []int{a}})
				for b := range 8 {
					add(fixture{Methods: methods, Stop: stop, Codes: []int{a, b}})
					add(fixture{Methods: methods, Stop: stop, Codes: []int{a, b, 2, 0}})
				}
			}
		}
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-go-types-type-set-views", len(wants), &input) {
		if got != wants[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d exhaustive Lean type-set receipts\n", len(wants))
	must(os.Setenv("GOLEAN_TYPE_SET_VIEWS", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanTypeSetViews", "difftest/go/types/type-set-views/testdata/typeset_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
