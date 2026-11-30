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
	Mask, Query, Fold, Owner, Modifier, Name, Inst, Stop int
	Want                                                 string
}

func main() {
	rows := []struct {
		fixture
		wrong string
	}{
		{fixture{0, 0, 0, 1, 1, 0, 0, 0, "-1|false|6|6"}, "-1|false||"},
		{fixture{3, 1, 1, 1, 1, 1, 0, 0, "0|false|1,2|1"}, "1|false|1,2|1,2"},
		{fixture{3, 1, 0, 1, 2, 5, 0, 6, "1|false|1,2,6|1,2,6"}, "1|true|1,2|1,2"},
		{fixture{16, 4, 1, 0, 0, 4, 0, 6, "-1|false|5,6|5,6"}, "0|false|5|5"},
		{fixture{21, 3, 1, 1, 3, 5, 0, 2, "1|true|1,3,5|1,3,5"}, "1|false|1,3,5,6|1,3,5"},
		{fixture{31, 3, 1, 1, 2, 5, 1, 2, "2|true|1,2,3,4,5|1,2,3"}, "2|false|1,2,3,4,5,6|1,2,3"},
		{fixture{8, 2, 0, 4, 0, 2, 0, 0, "-1|true|4|4"}, "0|false|4,6|4"},
		{fixture{0, 5, 0, 0, 4, 5, 0, 6, "-1|true||"}, "-1|false|6|6"},
	}
	f, err := os.CreateTemp("", "golean-named-methods-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, row := range rows {
		must(enc.Encode(row.fixture))
		fmt.Fprintln(&input, row.Mask, row.Query, row.Fold, row.Owner, row.Modifier, row.Name, row.Inst, row.Stop)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_NAMED_METHODS", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanNamedMethodsIndependent",
		"difftest/go/types/named-methods/testdata/methods_test.go",
		"difftest/go/types/named-methods/review/testdata/instance_test.go"))
	for i, got := range check.LeanRows("godiff-go-types-named-methods", len(rows), &input) {
		if got != rows[i].Want || got == rows[i].wrong {
			log.Fatalf("row %d: got %q, want %q, alternative %q", i, got, rows[i].Want, rows[i].wrong)
		}
	}
	reviewInstances()
	log.Print("8 ordinary and 4 instantiated cases rejected 12 alternatives")
}

func reviewInstances() {
	type instanceFixture struct {
		Arg  int
		Ops  [3]int
		Want string
	}
	rows := []struct {
		instanceFixture
		wrong string
	}{
		{instanceFixture{3, [3]int{1, 1, -1}, "12:19:true/1/true/false|12:19:true/1/true/false|11:3:false/2/true/false"},
			"12:19:true/1/true/false|12:19:true/2/true/false|11:3:false/3/false/true"},
		{instanceFixture{2, [3]int{2, -2, 1}, "13:4:false/1/true/false|11:2:false,12:18:true/3/false/true|12:18:true/3/false/true"},
			"13:2:false/1/true/false|11:2:false,12:18:true/3/false/true|12:18:true/3/false/true"},
		{instanceFixture{1, [3]int{-1, 2, -3}, "11:1:false/1/true/false|13:4:false/2/true/false|11:1:false,12:17:true,13:4:false/3/false/true"},
			"11:1:false/1/true/false|13:4:false/2/true/false|11:1:false,12:17:true,13:4:false/3/true/true"},
		{instanceFixture{2, [3]int{-2, -1, -3}, "11:2:false,12:18:true/2/true/false|11:2:false/2/true/false|11:2:false,12:18:true,13:4:false/3/false/true"},
			"11:2:false,12:18:false/2/true/false|11:2:false/2/true/false|11:2:false,12:18:false,13:4:false/3/false/true"},
	}
	f, err := os.CreateTemp("", "golean-named-instances-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, row := range rows {
		must(enc.Encode(row.instanceFixture))
		fmt.Fprintln(&input, -1, row.Arg, row.Ops[0], row.Ops[1], row.Ops[2])
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_NAMED_INSTANCE", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanNamedMethodInstances",
		"difftest/go/types/named-methods/testdata/instances_test.go"))
	for i, got := range check.LeanRows("godiff-go-types-named-methods", len(rows), &input) {
		if got != rows[i].Want || got == rows[i].wrong {
			log.Fatalf("instantiated row %d: got %q, want %q, alternative %q", i, got, rows[i].Want, rows[i].wrong)
		}
	}
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
