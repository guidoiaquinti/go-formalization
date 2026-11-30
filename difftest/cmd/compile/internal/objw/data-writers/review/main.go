package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Offset, Width, PtrSize, Size, Kind int
	Value                              uint64
	Big                                bool
	Data                               []byte
	Want                               string
}

func main() {
	const prefix = "170,0,0,0,0,0,0,0,"
	cases := []fixture{
		{8, 2, 4, 1, 2, 0x12345678, true, []byte{170}, strings.Join([]string{
			"9:9:4:" + prefix + "120", "10:10:4:" + prefix + "86,120", "12:12:4:" + prefix + "18,52,86,120",
			"12:12:4:" + prefix + "18,52,86,120", "10:10:4:" + prefix + "86,120", "9:9:4:" + prefix + "0", "13:13:4:" + prefix + "248,172,209,145,1",
		}, "|")},
		{0, 4, 8, 16, 1, 129, false, []byte{9, 8, 7, 6, 5}, strings.Join([]string{
			"1:16:3:129,8,7,6,5", "2:16:3:129,0,7,6,5", "4:16:3:129,0,0,0,5", "8:16:3:129,0,0,0,0,0,0,0",
			"4:16:3:129,0,0,0,5", "1:16:3:1,8,7,6,5", "2:16:3:129,1,7,6,5",
		}, "|")},
	}
	f, err := os.CreateTemp("", "golean-review-object-data-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		order := 0
		if c.Big {
			order = 1
		}
		fmt.Fprint(&input, c.Offset, " ", c.Value, " ", c.Width, " ", c.PtrSize, " ", order, " ", c.Size, " ", c.Kind)
		for _, b := range c.Data {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_OBJECT_DATA", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/objw", "TestGoLeanObjectDataWrites",
		"difftest/cmd/compile/internal/objw/data-writers/testdata/writes_test.go"))
	var mismatches [7]int
	for i, got := range check.LeanRows("godiff-compiler-object-data-writes", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want {
			log.Fatalf("fixture %d: got %q, want %q", i, got, cases[i].Want)
		}
		for j, field := range strings.Split(got, "|") {
			parts := strings.Split(field, ":")
			bytes := strings.Split(parts[3], ",")
			switch j {
			case 0:
				parts[0] = fmt.Sprint(cases[i].Offset)
			case 1, 2, 3, 4:
				width := [4]int{2, 4, cases[i].PtrSize, cases[i].Width}[j-1]
				start := cases[i].Offset / width * width
				slices.Reverse(bytes[start : start+width])
			case 5:
				if cases[i].Value%2 == 0 {
					bytes[len(bytes)-1] = "1"
				} else {
					bytes[0] = "0"
				}
			case 6:
				start := cases[i].Offset
				first, err := strconv.Atoi(bytes[start])
				must(err)
				bytes[start] = strconv.Itoa(first & 127)
			}
			parts[3] = strings.Join(bytes, ",")
			if field != strings.Join(parts, ":") {
				mismatches[j]++
			}
		}
	}
	if want := [7]int{2, 2, 2, 2, 2, 2, 2}; mismatches != want {
		log.Fatalf("mutation mismatches %v, want %v", mismatches, want)
	}
	fmt.Printf("%d independent pinned Go and Lean fixtures, mutation mismatches %v\n", len(cases), mismatches)
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
