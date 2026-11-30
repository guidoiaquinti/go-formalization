package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type field struct{ Name, Package int }
type fixture struct {
	Live, FieldPresent, TagPresent, Index, Stop int
	Fields                                      []field
	Tags                                        []int
	Want                                        string
}

func main() {
	fixed := []struct{ input, want string }{
		{"1 1 1 2 0 2 2 2 2 3 1 2 1", "duplicate|2|bounds|255,0|31|10|true:10,11:true|10,11|2|bounds|32|10"},
		{"1 1 1 0 1 2 7 0 3 2 1 2 0", "nilpanic|2|nil|255,0|31|nil,11|true:nil,11:true|nil,11|2|nil|32|nil,11"},
		{"0 0 0 0 0 0", "true::false|nilpanic|nilpanic|nilpanic|typedNil|nilpanic|nilpanic|nil|0|nilpanic|typedNil|"},
		{"1 1 0 1 1 2 1 2 1 3", "true:10,11:false|2|11||31|10,11|true:10,11:false|10,11|2|11|32|10,11"},
		{"1 1 1 -1 0 2 3 2 3 2 2", "true:10,11:true|2|bounds|bounds|31|10|true:10,11:true|10,11|2|bounds|32|10"},
		{"1 0 1 0 2 1 4 2 1", "excess|0|bounds|255,0|31||true::true|10|1|10|32|10"},
	}
	f, err := os.CreateTemp("", "golean-types-aggregate-review")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	var input bytes.Buffer
	for _, c := range fixed {
		fmt.Fprintln(&input, c.input)
		var r fixture
		var count int
		s := strings.NewReader(c.input)
		_, err := fmt.Fscan(s, &r.Live, &r.FieldPresent, &r.TagPresent, &r.Index, &r.Stop, &count)
		must(err)
		r.Fields = make([]field, count)
		for i := range r.Fields {
			_, err := fmt.Fscan(s, &r.Fields[i].Name, &r.Fields[i].Package)
			must(err)
		}
		for {
			var tag int
			if _, err := fmt.Fscan(s, &tag); err != nil {
				break
			}
			r.Tags = append(r.Tags, tag)
		}
		r.Want = c.want
		must(enc.Encode(r))
	}
	must(w.Flush())
	must(f.Close())
	for i, got := range check.LeanRows("godiff-go-types-aggregate-types", len(fixed), &input) {
		if got != fixed[i].want {
			log.Fatalf("fixture %d Lean %q want %q", i, got, fixed[i].want)
		}
	}
	must(os.Setenv("GOLEAN_AGGREGATE_TYPES", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanAggregateTypes", "difftest/go/types/aggregate-types/testdata/aggregate_test.go"))
	must(check.TestInPackage("go/types", "TestGoLeanAggregateReview", "difftest/go/types/aggregate-types/review/testdata/trace_test.go"))
	fmt.Printf("%d literal Go/Lean rows and native alias and iterator controls passed\n", len(fixed))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
