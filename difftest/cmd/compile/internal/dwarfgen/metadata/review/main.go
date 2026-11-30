package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Sort              bool
	Parents, Children [][2]int64
	Query             [2]int64
	Entries           [][2]int64
	I, J              int
	Want              string
}

func main() {
	rows := []fixture{
		{Parents: [][2]int64{{8, 15}, {0, 8}}, Query: [2]int64{5, 12}, Children: [][2]int64{{10, 12}, {5, 12}, {16, 17}}, Want: "false|range [5,12) not contained in { [8,15) [0,8) }|false|range [5,12) not contained in { [8,15) [0,8) }"},
		{Parents: [][2]int64{{2, 5}, {6, math.MaxInt64}}, Query: [2]int64{math.MaxInt64, math.MaxInt64}, Children: [][2]int64{{2, 5}, {6, 155}}, Want: "true||true|"},
		{Query: [2]int64{3, 3}, Want: "false|range [3,3) not contained in { }|true|"},
		{Sort: true, Want: "0|0|-"},
		{Sort: true, Entries: [][2]int64{{3, math.MinInt32}, {3, math.MaxInt32}, {4, -1}}, I: 0, J: 1, Want: "3|3|false|true|1:3:2147483647,0:3:-2147483648,2:4:-1|1:3:2147483647,0:3:-2147483648,2:4:-1"},
		{Sort: true, Entries: [][2]int64{{0, 7}, {math.MaxInt32, -1}}, I: 0, J: 1, Want: "2|2|true|true|1:2147483647:-1,0:0:7|1:2147483647:-1,0:0:7"},
		{Sort: true, Entries: [][2]int64{{2, -1}, {2, -1}}, I: 0, J: 1, Want: "2|2|false|false|1:2:-1,0:2:-1|1:2:-1,0:2:-1"},
		{Sort: true, Entries: [][2]int64{{2, 9}}, Want: "1|1|false|false|0:2:9|0:2:9"},
	}
	f, err := os.CreateTemp("", "golean-review-dwarf-metadata-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r))
		if r.Sort {
			fmt.Fprint(&input, 1, " ", r.I, " ", r.J)
			for _, e := range r.Entries {
				fmt.Fprint(&input, " ", e[0], " ", e[1])
			}
		} else {
			fmt.Fprint(&input, 0, " ", len(r.Parents), " ", r.Query[0], " ", r.Query[1])
			for _, list := range [][][2]int64{r.Parents, r.Children} {
				for _, interval := range list {
					fmt.Fprint(&input, " ", interval[0], " ", interval[1])
				}
			}
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_DWARF_METADATA", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/dwarfgen", "TestGoLeanDwarfMetadata", "difftest/cmd/compile/internal/dwarfgen/metadata/testdata/metadata_test.go"))
	var counts [8]int
	for i, got := range check.LeanRows("godiff-compiler-dwarf-metadata", len(rows), &input) {
		fields, want := strings.Split(got, "|"), strings.Split(rows[i].Want, "|")
		if len(fields) != len(want) {
			log.Fatalf("row %d got %d fields, want %d", i, len(fields), len(want))
		}
		for j, field := range fields {
			if field == want[j] {
				continue
			}
			slot := j + 2
			if !rows[i].Sort {
				slot = j / 2
			} else if len(rows[i].Entries) == 0 && j == 2 {
				log.Fatal("unexpected empty ordering observation")
			}
			counts[slot]++
			fmt.Printf("row %d field %d: got %q, want %q\n", i+1, j+1, field, want[j])
		}
	}
	fmt.Printf("%d literal DWARF metadata fixtures, mismatches %v\n", len(rows), counts)
	if counts != [8]int{} {
		os.Exit(1)
	}
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
