package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type row struct {
	ID, StopFirst, StopSecond, Refresh int
	Want                               string
}

func main() {
	rows := []struct {
		row
		reject string
	}{
		{row{ID: 11, Want: "true|11:4|true|4|11:4|11:4|true"}, "true|10:4|true|4|10:4|10:4|true"},
		{row{ID: 16, StopFirst: 1, Want: "false|0:0|false|0|0:0|0:0|false"}, "true||true||||false"},
		{row{ID: 17, Want: "true|0:0|true|0|0:0|0:0|false"}, "true||true||||true"},
		{row{ID: 18, StopFirst: 2, StopSecond: 1, Want: "false|4:4,10:4|false|4,4|4:4,10:4|4:4|true"}, "true|4:4,10:4,5:5|true|4,4,5|4:4,10:4,5:5|4:4|true"},
		{row{ID: 18, StopFirst: 1, Refresh: 1, Want: "false|4:4|false|4|4:4|1:1|true"}, "false|4:4|false|4|4:4|4:4,10:4,5:5|true"},
		{row{ID: 19, Want: "true|13:1,4:4|true|1,4|13:1,4:4|13:1,4:4|false"}, "true|12:1,4:4|true|1,4|12:1,4:4|12:1,4:4|true"},
		{row{ID: 20, Want: "true|4:4,10:4,5:5|true|4,4,5|4:4,10:4,5:5|4:4,10:4,5:5|true"}, "true|20:9|true|9|20:9|20:9|true"},
		{row{ID: 21, Want: "true|11:10|true|10|11:10|11:10|true"}, "true|11:4|true|4|11:4|11:4|true"},
		{row{ID: 22, Want: "true|2:2|true|2|2:2|2:2|true"}, "true|2:2|true|2|2:2|2:2|false"},
		{row{ID: 3, Want: "true|3:3|true|3|3:3|3:3|false"}, "true|3:3|true|3|3:3|3:3|true"},
		{row{ID: 15, Want: "true|15:15|true|15|15:15|15:15|false"}, "true|15:15|true|15|15:15|15:15|true"},
	}

	f, err := os.CreateTemp("", "golean-underlying-sequence-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	must(enc.Encode(len(rows)))
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r.row))
		fmt.Fprintln(&input, r.ID, r.StopFirst, r.StopSecond, r.Refresh)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_UNDERLYING_SEQUENCE", f.Name()))
	must(os.Setenv("GOLEAN_UNDERLYING_SEQUENCE_COUNT", strconv.Itoa(len(rows))))
	must(check.TestInPackage("go/types", "TestGoLeanUnderlyingSequence", "difftest/go/types/underlying-sequence/testdata/under_test.go"))
	for i, got := range check.LeanRows("godiff-go-types-underlying-sequence", len(rows), &input) {
		r := rows[i]
		if got != r.Want || got == r.reject {
			log.Fatalf("row %d: Lean %q, want %q, reject %q", i, got, r.Want, r.reject)
		}
	}
	fmt.Printf("%d literal underlying-sequence controls rejected %d altered outcomes\n", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
