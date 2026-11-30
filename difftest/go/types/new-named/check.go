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
	Mode, Checker, Obj, Linked, RHS, Methods int
	Want                                     string
}

func (r fixture) expected() string {
	if r.Obj == 0 || r.Mode == 0 && (r.RHS == 3 || r.RHS == 4) {
		return "panic"
	}
	link := 10
	if r.Linked != 0 {
		link = 9
	}
	under := 0
	if r.Mode == 0 {
		under = r.RHS
	}
	return fmt.Sprintf("%d|%d|%d|%s|%t|%t|%d|%t|%t", r.Obj, link, r.RHS, []string{"nil", "[]", "[1,2,1]"}[r.Methods],
		r.Mode == 1 && r.Checker != 0, r.Mode == 0 && r.RHS == 0, under, under != 0, under != 0)
}

func main() {
	f, err := os.CreateTemp("", "golean-new-named-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	var wants []string
	for mode := range 2 {
		for checker := range 2 {
			for obj := range 3 {
				for linked := range 2 {
					for rhs := range 8 {
						for methods := range 3 {
							if mode == 0 && checker != 0 {
								continue
							}
							r := fixture{Mode: mode, Checker: checker, Obj: obj, Linked: linked, RHS: rhs, Methods: methods}
							r.Want = r.expected()
							wants = append(wants, r.Want)
							must(enc.Encode(r))
							fmt.Fprintln(&input, mode, checker, obj, linked, rhs, methods)
						}
					}
				}
			}
		}
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-go-types-new-named", len(wants), &input) {
		if got != wants[i] {
			log.Fatalf("row %d Lean %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d exhaustive Lean named-constructor rows\n", len(wants))
	must(os.Setenv("GOLEAN_NEW_NAMED", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanNewNamed", "difftest/go/types/new-named/testdata/named_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
