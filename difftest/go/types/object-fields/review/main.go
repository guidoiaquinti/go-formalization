package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Live, Parent, Pos, Pkg, Type, ScopePos, NextParent, NextType, NextPos int
	Order, NextOrder                                                      uint32
	Name                                                                  []byte
	Want                                                                  string
}

func main() {
	rows := []fixture{
		{1, 1, -3, 2, 1, 11, 2, 0, -21, 0, 4294967295, []byte{255, 0}, "1|-3|2|255,0|typedNil|abstract|0|11|2/-3/2/255,0/typedNil/0/11|1/-3/2/255,0/nil/0/11|1/-3/2/255,0/typedNil/4294967295/11|1/-3/2/255,0/typedNil/0/-21"},
		{1, 2, 4, 1, 3, -17, 0, 1, 28, 4294967295, 0, []byte{'a'}, "2|4|1|97|3|abstract|4294967295|-17|nil/4/1/97/3/4294967295/-17|2/4/1/97/typedNil/4294967295/-17|assertion|2/4/1/97/3/4294967295/28"},
		{0, 0, 0, 0, 0, 0, 2, 1, -1, 0, 0, nil, "nilpanic|nilpanic|nilpanic|nilpanic|nilpanic|abstract|nilpanic|nilpanic|nilpanic|nilpanic|assertion|nilpanic"},
		{0, 0, 0, 0, 0, 0, 1, 3, 2, 0, 1, nil, "nilpanic|nilpanic|nilpanic|nilpanic|nilpanic|abstract|nilpanic|nilpanic|nilpanic|nilpanic|nilpanic|nilpanic"},
	}
	f, err := os.CreateTemp("", "golean-object-fields-review-")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r))
		fmt.Fprint(&input, r.Live, " ", r.Parent, " ", r.Pos, " ", r.Pkg, " ", r.Type, " ", r.Order,
			" ", r.ScopePos, " ", r.NextParent, " ", r.NextType, " ", r.NextOrder, " ", r.NextPos)
		for _, b := range r.Name {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	wrong := [12]string{"nil", "0", "nil", "", "nil", "nilpanic", "0", "0", "", "", "nilpanic", ""}
	var rejected [12]int
	for i, got := range check.LeanRows("godiff-go-types-object-fields", len(rows), &input) {
		if got != rows[i].Want {
			log.Fatalf("row %d: Lean %q, expected %q", i, got, rows[i].Want)
		}
		fields := strings.Split(got, "|")
		if i == 0 {
			// Mutators accidentally leaving the receiver unchanged.
			initial := "1/-3/2/255,0/typedNil/0/11"
			wrong[8], wrong[9], wrong[11] = initial, initial, initial
		} else if i == 1 {
			initial := "2/4/1/97/3/4294967295/-17"
			wrong[8], wrong[9], wrong[11] = initial, initial, initial
		} else {
			wrong[8], wrong[9], wrong[11] = "nilpanic", "nilpanic", "nilpanic"
		}
		for j, field := range fields {
			if field != wrong[j] {
				rejected[j]++
			}
		}
	}
	if want := [12]int{4, 4, 4, 4, 4, 4, 3, 4, 2, 2, 3, 2}; rejected != want {
		log.Fatalf("mutation counts %v, expected %v", rejected, want)
	}
	must(os.Setenv("GOLEAN_TYPES_OBJECT_FIELDS", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanObjectFields", "difftest/go/types/object-fields/testdata/fields_test.go"))
	fmt.Printf("go/types object field review: %d pinned Go/Lean rows and mutant rejections %v\n", len(rows), rejected)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
