package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type view struct{ ID, Len, Cap int }

type fixture struct {
	A, B view
	Tag  int
	Want string
}

func main() {
	rows := []fixture{
		{view{}, view{1, 0, 0}, 11, "0:0:0/1:0:0/11/11/0:0:0/1:0:0/11"},
		{view{1, 0, 0}, view{}, 12, "1:0:0/0:0:0/12/12/1:0:0/0:0:0/12"},
		{view{2, 0, 4}, view{3, 0, 4}, 21, "2:0:4/3:0:4/21/21/2:0:4/3:0:4/21"},
		{view{2, 3, 8}, view{3, 2, 2}, 22, "2:3:8/3:2:2/22/22/2:3:8/3:2:2/22"},
		{view{2, 8, 8}, view{}, 27, "2:8:8/0:0:0/27/27/2:8:8/0:0:0/27"},
	}
	f, err := os.CreateTemp("", "golean-review-ir-init-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for i := range rows {
		r := &rows[i]
		r.Want += "/" + r.Want
		must(enc.Encode(*r))
		fmt.Fprintln(&input, r.A.ID, r.A.Len, r.A.Cap, r.B.ID, r.B.Len, r.B.Cap, r.Tag)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_IR_MINI_INIT", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/ir", "TestGoLeanMiniInit", "difftest/cmd/compile/internal/ir/mini-init/testdata/init_test.go"))
	var counts [6]int
	for i, got := range check.LeanRows("godiff-compiler-ir-mini-init", len(rows), &input) {
		fields, want := strings.Split(got, "/"), strings.Split(rows[i].Want, "/")
		if len(fields) != len(want) {
			log.Fatalf("row %d got %d fields", i+1, len(fields))
		}
		failed := [6]bool{}
		for j, field := range fields {
			if field != want[j] {
				slot := 2
				if j%7 == 0 {
					slot = 0
				} else if j%7 < 3 {
					slot = 1
				}
				failed[j/7*3+slot] = true
				fmt.Printf("row %d field %d: got %q, want %q\n", i+1, j+1, field, want[j])
			}
		}
		for j, fail := range failed {
			if fail {
				counts[j]++
			}
		}
	}
	fmt.Printf("%d literal IR initializer fixtures, mismatches %v\n", len(rows), counts)
	if counts != [6]int{} {
		os.Exit(1)
	}
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
