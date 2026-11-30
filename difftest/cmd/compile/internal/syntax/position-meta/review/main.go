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
	V    [8]uint64
	Want string
}

func main() {
	rows := []fixture{
		{[8]uint64{0, 2, 3, 9, 7, 0, 9, 0},
			"0:0:9|0:0:9|false|0|0|9|0||0|0|1:1:1:original.go:1:1:false|1:2:3:mapped.go:9:7:false/2:2:3:nested.go:9:7:true/0:2:3:detached.go:9:7:false"},
		{[8]uint64{3, 10, 20, 100, 40, 0, 8, 1},
			"3:10:28|3:10:28|true|3|10|28|1|nested.go|100|48|1:1:1:original.go:1:1:false|1:10:20:mapped.go:100:40:true/2:10:20:nested.go:100:40:false/0:10:20:detached.go:100:40:false"},
		{[8]uint64{2, 10, 20, 100, 40, 1, 8, 0},
			"2:11:28|2:11:28|true|2|11|28|1|mapped.go|101|28|1:1:1:original.go:1:1:false|1:10:20:mapped.go:100:40:false/2:10:20:nested.go:100:40:true/0:10:20:detached.go:100:40:false"},
		{[8]uint64{4, 7, 2, 0, 0, 1, 1, 1},
			"4:8:3|4:8:3|true|4|8|3|0|detached.go|0|0|1:1:1:original.go:1:1:false|1:7:2:mapped.go:0:0:true/2:7:2:nested.go:0:0:false/0:7:2:detached.go:0:0:false"},
		{[8]uint64{1, 1, 2, 1<<30 + 5, 4, 1<<30 + 1, 2, 0},
			"1:1073741824:2|1:1073741824:2|true|1|1073741824|2|1|original.go|1073741824|2|1:1:1:original.go:1:1:false|1:1:2:mapped.go:1073741824:4:false/2:1:2:nested.go:1073741824:4:true/0:1:2:detached.go:1073741824:4:false"},
		{[8]uint64{1, 1, 2, 3, 1<<30 + 5, 3, 1<<30 + 1, 1},
			"1:3:1073741824|1:3:1073741824|true|1|3|1073741824|1|original.go|3|1073741824|1:1:1:original.go:1:1:false|1:1:2:mapped.go:3:1073741824:true/2:1:2:nested.go:3:1073741824:false/0:1:2:detached.go:3:1073741824:false"},
	}
	f, err := os.CreateTemp("", "golean-position-review-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, row := range rows {
		must(enc.Encode(row))
		v := row.V
		fmt.Fprintln(&input, v[0], v[1], v[2], v[3], v[4], v[5], v[6], v[7])
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_SYNTAX_POSITIONS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/syntax", "TestGoLeanSyntaxPositionMetadata", "difftest/cmd/compile/internal/syntax/position-meta/testdata/position_test.go"))
	var failures, rejected [12]int
	for i, got := range check.LeanRows("godiff-compiler-syntax-position-meta", len(rows), &input) {
		fields := strings.Split(got, "|")
		want := strings.Split(rows[i].Want, "|")
		if len(fields) != len(failures) {
			log.Fatalf("row %d has %d fields", i+1, len(fields))
		}
		v := rows[i].V
		line, col := v[5], v[6]
		if v[0] >= 2 {
			line += v[1]
			col += v[2]
		}
		rootName := ""
		if fields[6] != "0" {
			rootName = "original.go"
		}
		mutants := [12]string{
			fmt.Sprintf("%d:%d:%d", v[0], line, col), // omit saturation
			"0:0:0",                                  // replace the position with zero
			fmt.Sprint(col != 0),                     // determine knownness from the column
			fields[6],                                // return the file root instead of the immediate base
			fields[8], fields[9],                     // return relative coordinates from absolute accessors
			fields[3], rootName, // stop at the immediate base, or use the file's name
			fields[4], fields[5], // skip relative coordinate adjustments
			"0:1:1:original.go:1:1:false",                     // omit self-rooting
			strings.ReplaceAll(fields[11], ":true", ":false"), // drop the supplied trim flag
		}
		for j := range fields {
			if fields[j] != mutants[j] {
				rejected[j]++
			}
			if fields[j] != want[j] {
				failures[j]++
				fmt.Printf("row %d field %d: got %q, want %q\n", i+1, j+1, fields[j], want[j])
			}
		}
	}
	fmt.Printf("%d literal position fixtures, mismatches per declaration %v\n", len(rows), failures)
	if failures != [12]int{} {
		os.Exit(1)
	}
	if want := [12]int{2, 6, 1, 3, 3, 3, 3, 3, 3, 3, 6, 6}; rejected != want {
		log.Fatalf("mutant failures %v, want %v", rejected, want)
	}
	fmt.Printf("position metadata mutant failures per declaration %v\n", rejected)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
