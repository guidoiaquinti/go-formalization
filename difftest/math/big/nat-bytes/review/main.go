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
	X, Z, Payload, Buffer, Want           string
	N, Cap, Len, Nil, InputLen, OutputLen int
}

func highLow(width, high, low int) string {
	n := new(big.Int).Lsh(big.NewInt(int64(high)), uint(width))
	return n.Add(n, big.NewInt(int64(low))).String()
}

func main() {
	width := strconv.IntSize
	word := width / 8
	before := highLow(width, 9, 17)
	retained := highLow(width, 9, 258)
	rows := []fixture{
		{X: "258", Z: before, Payload: "1", Buffer: "99", N: 1, Cap: 4, Len: 2, InputLen: word + 1, OutputLen: 1,
			Want: "panic:2|1:4:0:1:1:1|0"},
		{X: "258", Z: before, Payload: "258", Buffer: highLow(width, 255, 10), N: 1, Cap: 4, Len: 2, InputLen: 2, OutputLen: word + 1,
			Want: fmt.Sprintf("%d:%s|1:4:0:1:%s:%s|258", word-1, highLow(width, 255, 258), retained, retained)},
		{X: "0", Z: "9", Payload: "0", Buffer: "77", Cap: 4, Len: 1, OutputLen: 1, Want: "1:77|0:4:0:1:9:9|0"},
		{X: "257", Z: before, Payload: "258", Buffer: "99", N: 1, Cap: 4, Len: 2, InputLen: word + 1, OutputLen: 2,
			Want: "0:257|1:4:0:1:258:258|1"},
	}
	f, err := os.CreateTemp("", "golean-review-nat-bytes-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r))
		fmt.Fprintln(&input, width, r.X, r.N, r.Z, r.Cap, r.Len, r.Nil, r.InputLen, r.Payload, r.OutputLen, r.Buffer)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_NAT_BYTES", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatBytes", "difftest/math/big/nat-bytes/testdata/bytes_test.go"))
	var counts [3]int
	for i, got := range check.LeanRows("godiff-math-big-nat-bytes", len(rows), &input) {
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
	fmt.Printf("%d literal byte conversion fixtures, mismatches %v\n", len(rows), counts)
	if counts != [3]int{} {
		os.Exit(1)
	}
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
