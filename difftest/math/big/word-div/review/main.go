package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Z, X, Want              string
	Cap, Len, Nil, M, Alias int
	D, Hi, Lo               uint64
}

func main() {
	width := strconv.IntSize
	max := strconv.FormatUint(^uint64(0)>>(64-width), 10)
	half := uint64(1) << (width - 1)
	rows := []fixture{
		{Z: "9", X: "11", Cap: 4, Len: 1, M: 1, D: 2, Hi: 1, Lo: 1, Want: fmt.Sprintf("1:4:0:1:5:5:1|1|%d:1|%d:1|%s", half+5, half, max)},
		{Z: "11", X: "11", Cap: 4, Len: 1, M: 1, Alias: 1, D: 2, Hi: 1, Lo: 1, Want: fmt.Sprintf("1:4:0:1:5:5:1|1|%d:1|%d:1|%s", half+5, half, max)},
		{Z: "9", X: "11", Cap: 4, Len: 1, M: 1, Want: "panic:division by zero"},
		{Z: "9", X: "0", Cap: 4, Len: 1, D: 1, Want: "0:4:0:1:9:9:0|0|0:0|0:0|" + max},
	}
	if width == 64 {
		rows = append(rows, fixture{
			Z: "9", X: "0", Cap: 4, Len: 1,
			D: 9787338843392258819, Hi: 8658326411335270245, Lo: 17857903013113289489,
			Want: "0:4:0:1:9:9:0|0|0:8658326411335270245|16318831295431484882:511266737020081051|16320864605811524033",
		})
	}
	f, err := os.CreateTemp("", "golean-review-word-div-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r))
		fmt.Fprintln(&input, width, r.Z, r.Cap, r.Len, r.Nil, r.X, r.M, r.D, r.Hi, r.Lo)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_WORD_DIV", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanWordDiv", "difftest/math/big/word-div/testdata/div_test.go"))
	var counts [5]int
	for i, got := range check.LeanRows("godiff-math-big-word-div", len(rows), &input) {
		fields, want := strings.Split(got, "|"), strings.Split(rows[i].Want, "|")
		if len(fields) != len(want) {
			log.Fatalf("row %d got %d outputs, want %d", i+1, len(fields), len(want))
		}
		for j := range fields {
			if fields[j] != want[j] {
				counts[j]++
				fmt.Printf("row %d field %d: got %s, want %s\n", i+1, j+1, fields[j], want[j])
			}
		}
	}
	fmt.Printf("%d literal word division fixtures, mismatches %v\n", len(rows), counts)
	if counts != [5]int{} {
		os.Exit(1)
	}
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
