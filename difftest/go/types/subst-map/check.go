package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode       int
	Keys, Args []int
	Want       string
}

func lists(pool []int) [][]int {
	out := [][]int{nil}
	for _, a := range pool {
		out = append(out, []int{a})
		for _, b := range pool {
			out = append(out, []int{a, b})
		}
	}
	return out
}

func main() {
	params := lists([]int{4, 1, 2})
	values := lists([]int{0, 1, 2, 3, 4, 5})
	rows := []fixture{{Mode: 2}}
	for _, mode := range []int{0, 1} {
		args := values
		if mode == 1 {
			args = params
		}
		for _, ks := range params {
			for _, as := range args {
				rows = append(rows, fixture{Mode: mode, Keys: ks, Args: as})
			}
		}
	}
	var input bytes.Buffer
	for _, r := range rows {
		fmt.Fprint(&input, r.Mode, " ", len(r.Keys))
		for _, k := range r.Keys {
			fmt.Fprint(&input, " ", k)
		}
		for _, a := range r.Args {
			fmt.Fprint(&input, " ", a)
		}
		fmt.Fprintln(&input)
	}
	f, err := os.CreateTemp("", "golean-subst-map-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	for i, got := range check.LeanRows("godiff-go-types-subst-map", len(rows), &input) {
		rows[i].Want = got
		must(enc.Encode(rows[i]))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_SUBST_MAP", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanSubstMap", "difftest/go/types/subst-map/testdata/subst_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
