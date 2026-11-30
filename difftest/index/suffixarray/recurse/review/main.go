package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	IDs         []byte
	Middle, Old int
	Want        string
}

func main() {
	cases := []fixture{
		{[]byte{0, 1, 0, 1}, 4, 4, "old/-1/73/2,0,3,1/0,1,0,1"},
		{[]byte{0, 1, 0, 1}, 4, 3, "middle/71/-1/2,0,3,1/0,1,0,1"},
		{[]byte{0, 1, 0, 1}, 3, 4, "old/-1/73/2,0,3,1/0,1,0,1"},
		{[]byte{0, 1, 0, 1}, 3, 3, "fresh/71/73/2,0,3,1/0,1,0,1"},
		{[]byte{1, 0, 1, 0}, 0, 2, "fresh/71/-/3,1,2,0/1,0,1,0"},
		{[]byte{0, 0, 0}, 0, 0, "fresh/-/-/2,1,0/0,0,0"},
		{[]byte{2, 0, 1, 2, 0, 1}, 7, 6, "middle/71/-1/4,1,5,2,3,0/2,0,1,2,0,1"},
	}
	f, err := os.CreateTemp("", "suffix-recurse-review-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for i := range cases {
		c := &cases[i]
		c.Want += "|" + c.Want
		must(enc.Encode(*c))
		fmt.Fprint(&input, c.Middle, " ", c.Old)
		for _, v := range c.IDs {
			fmt.Fprint(&input, " ", v)
		}
		input.WriteByte('\n')
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_SUFFIX_RECURSE", f.Name()))
	must(check.TestInPackage("index/suffixarray", "TestGoLeanSuffixRecurse", "difftest/index/suffixarray/recurse/testdata/recurse_test.go"))
	rows := check.LeanRows("godiff-suffixarray-recurse", len(cases), strings.NewReader(input.String()))
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d got %q want %q", i, got, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, part int
		wrong     string
	}{
		{0, 0, "middle"}, {0, 1, "71"}, {1, 0, "fresh"}, {1, 2, "73"},
		{2, 2, "-1"}, {3, 0, "old"}, {4, 3, "1,3,0,2"},
		{5, 4, "2,1,0"}, {6, 3, "1,4,2,5,0,3"},
	} {
		for _, cell := range strings.Split(rows[m.row], "|") {
			if strings.Split(cell, "/")[m.part] == m.wrong {
				log.Fatalf("row %d component %d accepted incorrect observation", m.row, m.part)
			}
		}
	}
	fmt.Println("Seven pinned Go and Lean recursion fixtures reject nine incorrect observations per width")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
