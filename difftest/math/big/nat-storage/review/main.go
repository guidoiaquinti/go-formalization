package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/bits"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Backing, Source []uint64
	Length, Request int
	Nil             bool
	Value           uint64
	Want            string
}

func main() {
	const unchangedNil = "0:true:true::"
	for _, width := range []int{32, 64} {
		wideWord, uint64Word := unchangedNil, "2:false:false:0,1,0,0,0,0:"
		if width == 64 {
			wideWord = "1:false:false:4294967296:"
			uint64Word = wideWord
		}
		rows := []fixture{
			{nil, nil, 0, 1, true, 0, fields("1:false:false:0:", unchangedNil, unchangedNil, unchangedNil, unchangedNil, "0")},
			{[]uint64{5, 0, 0, 8}, []uint64{7}, 3, -1, false, 0, fields("panic:5,0,0,8", "1:false:true:7,0,0,8:7,0,0,8", "0:false:true:5,0,0,8:5,0,0,8", "0:false:true:5,0,0,8:5,0,0,8", "1:false:true:5,0,0,8:5,0,0,8", "1")},
			{nil, nil, 0, 2, true, 1 << 32, fields("2:false:false:0,0,0,0,0,0:", unchangedNil, wideWord, uint64Word, unchangedNil, "0")},
			{[]uint64{7, 5}, []uint64{9, 3}, 2, 2, false, 42, fields("2:false:true:7,5:7,5", "2:false:true:9,3:9,3", "1:false:true:42,5:42,5", "1:false:true:42,5:42,5", "2:false:true:7,5:7,5", "1")},
			{[]uint64{0, 0}, []uint64{7}, 2, 0, false, 0, fields("0:false:true:0,0:0,0", "1:false:true:7,0:7,0", "0:false:true:0,0:0,0", "0:false:true:0,0:0,0", "0:false:true:0,0:0,0", "1")},
		}
		checkRows(width, rows)
	}
}

func checkRows(width int, rows []fixture) {
	f, err := os.CreateTemp("", "golean-nat-storage-review-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, row := range rows {
		must(enc.Encode(row))
		nilFlag := 0
		if row.Nil {
			nilFlag = 1
		}
		fmt.Fprintf(&input, "%d %d %d %d %d %d", width, row.Length, len(row.Backing), nilFlag, row.Request, row.Value)
		for _, words := range [][]uint64{row.Backing, row.Source} {
			for _, w := range words {
				fmt.Fprint(&input, " ", w)
			}
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	actual := check.LeanRows("godiff-big-nat-storage", len(rows), &input)
	for i, result := range actual {
		if result != rows[i].Want {
			log.Fatalf("width %d row %d: got %q, expected %q", width, i, result, rows[i].Want)
		}
	}
	// One source-plausible mutation per declaration, with the fixture that exposes it.
	fieldsAt := func(row, field int) string { return strings.Split(actual[row], "|")[field] }
	mutants := []struct {
		row, field int
		wrong      string
	}{
		{0, 0, "1:false:false:0,0,0,0,0:"},     // allocate four surplus slots for a singleton
		{3, 1, "2:false:true:7,5:7,5"},         // resize without copying
		{1, 2, "1:false:true:0,0,0,8:0,0,0,8"}, // write a logical zero limb
		{2, 3, map[int]string{32: "1:false:false:4294967296:", 64: "2:false:false:0,1,0,0,0,0:"}[width]},
		{1, 4, "3:false:true:5,0,0,8:5,0,0,8"}, // retain high zero limbs
		{4, 5, "-1"},                           // normalize before comparing lengths
	}
	for i, m := range mutants {
		if got := fieldsAt(m.row, m.field); got == m.wrong {
			log.Fatalf("width %d accepted mutant %d", width, i)
		}
	}
	if width == bits.UintSize {
		must(os.Setenv("GOLEAN_NAT_STORAGE_ROWS", f.Name()))
		must(check.TestInPackage("math/big", "TestGoLeanNatStorage", "difftest/math/big/nat-storage/testdata/storage_test.go"))
	}
	fmt.Printf("nat storage review width %d: %d fixtures, %d mutations rejected\n", width, len(rows), len(mutants))
}

func fields(out ...string) string { return strings.Join(out, "|") }

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
