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

func main() {
	cases := []struct {
		In, Out []int32
		Meta    [11]int
		Want    string
	}{
		{nil, nil, [11]int{0, 0, 1, 3, 0, 0, 0, math.MinInt32, 4, 3, 3}, "true:0:|false:3:|-|-|-2147483648|I3"},
		{[]int32{5, 7}, []int32{11, 17}, [11]int{2, 5, 0, 4, 0, 1, 0, -3, 4, 3, 4}, "false:5:5,7|false:4:11,17|7|11|-3|F0"},
		{[]int32{5, 5}, []int32{9, 9}, [11]int{2, 4, 0, 2, 0, 1, 1, math.MaxInt32, 4, 3, 7}, "false:4:5,5|false:2:9,9|5|9|2147483647|<?>7"},
		{nil, []int32{8}, [11]int{0, 4, 0, 1, 0, 0, 0, 0, 0, 0, 255}, "false:4:|false:1:8|-|8|0|<?>255"},
	}
	f, err := os.CreateTemp("", "abi-assignment-review-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range cases {
		for i, field := range c.Meta {
			if i > 0 {
				fmt.Fprint(&input, " ")
			}
			fmt.Fprint(&input, field)
		}
		for _, xs := range [][]int32{c.In, c.Out} {
			for _, x := range xs {
				fmt.Fprint(&input, " ", x)
			}
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_ABI_ASSIGNMENT_METADATA", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/abi", "TestGoLeanABIAssignmentMetadata",
		"difftest/cmd/compile/internal/abi/assignment-metadata/testdata/assignment_test.go"))
	rows := check.LeanRows("godiff-compiler-abi-assignment-metadata", len(cases), &input)
	for i, row := range rows {
		if row != cases[i].Want {
			log.Fatalf("row %d: got %q, want %q", i, row, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, column int
		wrong       string
	}{
		{3, 0, "true:0:"}, {0, 1, "true:0:"}, {1, 2, "5"}, {1, 3, "17"}, {0, 4, "0"}, {1, 5, "I4"}, {2, 5, "F3"},
	} {
		if strings.Split(rows[m.row], "|")[m.column] == m.wrong {
			log.Fatalf("row %d column %d accepted mutant", m.row, m.column)
		}
	}
	fmt.Println("Four independent native and Lean fixtures reject seven incorrect results.")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
