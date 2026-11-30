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

type fixture struct {
	Presence, Values, SourcePresence, SourceValues, Mask uint64
	Want                                                 string
}

func main() {
	cases := []fixture{
		{7, 3, 2, 0, 7, "unit|7:1|7:7|true|true|0:0"},
		{6, 2, 4, 1, 6, "unit|6:3|6:0|true|true|0:0"},
		{2, 0, 0, 4, 6, "unit|2:4|6:0|false|true|0:0"},
		{1, 1, 0, 0, 1, "unit|1:1|1:1|true|true|0:0"},
		{2, 4, 0, 0, 4, "unit|2:4|6:0|true|false|2:0"},
		{2, 4, 0, 0, 5, "unit|2:4|6:4|true|false|2:0"},
	}
	var input bytes.Buffer
	file, err := os.CreateTemp("", "golean-json-flags-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	for _, c := range cases {
		fmt.Fprintln(&input, c.Presence, c.Values, c.SourcePresence, c.SourceValues, c.Mask)
		must(enc.Encode(c))
	}
	must(file.Close())

	var rejected [7]int
	for i, raw := range check.LeanRows("godiff-json-flags", len(cases), &input) {
		c := cases[i]
		if raw != c.Want {
			log.Fatalf("row %d: Lean = %q, want %q", i, raw, c.Want)
		}
		fields := strings.Split(raw, "|")
		p, v, sp, sv, mask := c.Presence, c.Values, c.SourcePresence, c.SourceValues, c.Mask
		id := mask &^ 1
		mutants := []struct {
			field  int
			output string
		}{
			{1, fmt.Sprintf("%d:%d", p|sp, v|sv)},
			{1, fmt.Sprintf("%d:%d", p|sp, (v&^sp)|(sv&sp))},
			{2, fmt.Sprintf("%d:%d", p|id, v|(mask&1)*id)},
			{2, fmt.Sprintf("%d:%d", p|mask, (v&^id)|(mask&1)*id)},
			{3, fmt.Sprint(p&mask != 0)},
			{4, fmt.Sprint(v&mask != 0)},
			{5, fmt.Sprintf("%d:%d", p, v&^mask)},
		}
		for j, mutant := range mutants {
			if fields[mutant.field] != mutant.output {
				rejected[j]++
			}
		}
	}
	if want := [7]int{1, 2, 2, 1, 3, 3, 4}; rejected != want {
		log.Fatalf("flag mutation mismatches = %v, want %v", rejected, want)
	}
	must(os.Setenv("GOLEAN_JSON_FLAGS", file.Name()))
	const pkg = "encoding/json/internal/jsonflags"
	const dir = "difftest/encoding/json/internal/jsonflags/flags/"
	must(check.TestInPackage(pkg, "TestGoLeanJSONFlags", dir+"testdata/flags_test.go"))
	must(check.TestInPackage(pkg, "TestGoLeanJSONOptionsMarker", dir+"review/testdata/marker_test.go"))
	fmt.Printf("Six native and Lean fixtures passed. Flag mutant failures: %v. Marker mutant failures: 5.\n", rejected)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
