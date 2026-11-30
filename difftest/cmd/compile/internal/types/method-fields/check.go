package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type profile struct {
	Nil   bool
	Cap   int
	Items []int
}
type fixture struct {
	Inputs [3]profile
	Want   string
}

func main() {
	profiles := []profile{
		{Nil: true}, {}, {Cap: 2},
		{Cap: 1, Items: []int{0}}, {Cap: 2, Items: []int{1}},
		{Cap: 3, Items: []int{2, 1}}, {Cap: 2, Items: []int{1, 1}},
		{Cap: 4, Items: []int{2, 0, 1}},
	}
	f, err := os.CreateTemp("", "golean-method-fields-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	var want []string
	project := func(id int, p profile) string {
		if len(p.Items) == 0 {
			return "nil"
		}
		var items []string
		for _, token := range p.Items {
			items = append(items, strconv.Itoa(token))
		}
		return fmt.Sprintf("%d:%d:%s", id, p.Cap, strings.Join(items, ","))
	}
	for _, a := range profiles {
		for _, b := range profiles {
			for _, c := range profiles {
				direct, all, next := project(1, a), project(2, b), project(3, c)
				expected := strings.Join([]string{direct, next, direct, all, next, all, direct, next}, "/")
				row := fixture{[3]profile{a, b, c}, expected}
				must(enc.Encode(row))
				for i, p := range row.Inputs {
					if i > 0 {
						fmt.Fprint(&input, " ")
					}
					fmt.Fprint(&input, p.Cap, " ", len(p.Items))
					for _, item := range p.Items {
						fmt.Fprint(&input, " ", item)
					}
				}
				fmt.Fprintln(&input)
				want = append(want, expected)
			}
		}
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-compiler-method-fields", len(want), strings.NewReader(input.String())) {
		if got != want[i] {
			log.Fatalf("row %d gave %q, want %q", i, got, want[i])
		}
	}
	must(os.Setenv("GOLEAN_COMPILER_METHOD_FIELDS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/types", "TestGoLeanMethodFields", "difftest/cmd/compile/internal/types/method-fields/testdata/fields_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
