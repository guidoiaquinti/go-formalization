package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Z, X, Y, Want                      string
	Capacity, Length, Nil, M, N, Alias int
}

func main() {
	width := strconv.IntSize
	max := strconv.FormatUint(^uint64(0)>>(64-width), 10)
	low := strconv.FormatUint((^uint64(0)>>(64-width))-1, 10)
	base := new(big.Int).Lsh(big.NewInt(1), uint(width)).String()
	basePlusOne := new(big.Int).Add(new(big.Int).Lsh(big.NewInt(1), uint(width)), big.NewInt(1)).String()
	rows := []fixture{
		{Z: "9", X: "1", Y: "2", Capacity: 4, Length: 1, M: 1, N: 1, Want: "1:4:0:1:3:3|panic:underflow:" + max + "|1:4:0:1:10:10"},
		{Z: "9", X: "1", Y: base, Capacity: 4, Length: 1, M: 1, N: 2, Want: "2:4:0:1:" + basePlusOne + ":" + basePlusOne + "|panic:underflow:9|1:4:0:1:10:10"},
		{Z: max, X: max, Y: "1", Capacity: 3, Length: 1, M: 1, N: 1, Alias: 1, Want: "2:3:0:1:" + base + ":" + base + "|1:3:0:1:" + low + ":" + low + "|1:3:0:1:" + low + ":" + low},
		{Z: "9", X: "7", Y: "7", Capacity: 4, Length: 2, M: 1, N: 1, Want: "1:4:0:1:14:14|0:4:0:1:0:0|2:4:0:1:16:16"},
		{Z: "0", X: "0", Y: "0", Nil: 1, Want: "0:0:1:1:0:0|0:0:1:1:0:0|0:0:1:1:0:0"},
	}
	f, err := os.CreateTemp("", "golean-review-nat-add-sub-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r))
		fmt.Fprintln(&input, width, r.Z, r.Capacity, r.Length, r.Nil, r.X, r.M, r.Y, r.N)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_NAT_ADD_SUB", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatAddSub", "difftest/math/big/nat-add-sub/testdata/add_sub_test.go"))
	var counts [3]int
	for i, got := range check.LeanRows("godiff-math-big-nat-add-sub", len(rows), &input) {
		fields, want := strings.Split(got, "|"), strings.Split(rows[i].Want, "|")
		if len(fields) != len(counts) {
			log.Fatalf("row %d got %d fields", i+1, len(fields))
		}
		for j := range fields {
			if fields[j] != want[j] {
				counts[j]++
				fmt.Printf("row %d field %d: got %s, want %s\n", i+1, j+1, fields[j], want[j])
			}
		}
	}
	fmt.Printf("%d literal natural arithmetic fixtures, mismatches %v\n", len(rows), counts)
	if counts != [3]int{} {
		os.Exit(1)
	}
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
