package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	H, T        uint32
	X, Old, New uint64
	Want        string
}

func main() {
	const high = uint64(0xffffffff00000009)
	const mixed = uint64(0x200000003)
	rows := []fixture{
		{1, 2, high, high, 31, fmt.Sprintf("4294967298|4294967295|9|4294967295,9|%d|true,31|9|%d|0", high, uint64(0xfffffffe00000009))},
		{math.MaxUint32, 0, 7, 6, 19, fmt.Sprintf("%d|0|7|0,7|7|false,7|4294967303|%d|0", uint64(0xffffffff00000000), uint64(0xffffffff00000007))},
		{0, 15, mixed, 0x100000003, 11, fmt.Sprintf("15|2|3|2,3|%d|false,%d|%d|%d|0", mixed, mixed, uint64(0x300000003), uint64(0x100000003))},
	}
	file, err := os.CreateTemp("", "golean-headtail-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range rows {
		fmt.Fprintln(&input, c.H, c.T, c.X, c.Old, c.New)
		must(encoder.Encode(c))
	}
	must(file.Close())
	results := check.LeanRows("godiff-runtime-head-tail-index", len(rows), &input)
	for i, got := range results {
		if got != rows[i].Want {
			log.Fatalf("row %d got %q, want %q", i, got, rows[i].Want)
		}
	}
	decimal := func(n uint64) string { return strconv.FormatUint(n, 10) }
	mutations := []struct {
		row, col int
		wrong    string
	}{
		{0, 0, "8589934593"}, // swap head and tail at packing
		{0, 1, "9"},
		{0, 2, "4294967295"},
		{0, 3, "9,4294967295"},
		{0, 4, "9"}, // load only tail
		{0, 5, "false," + decimal(high)},
		{1, 5, "true,19"},         // CAS checks only head
		{2, 5, "true,11"},         // CAS checks only tail
		{0, 6, decimal(high + 1)}, // add one to the low half
		{1, 7, "6"},               // subtract one from the low half
		{0, 8, "9"},               // reset only the high half
	}
	for _, m := range mutations {
		if strings.Split(results[m.row], "|")[m.col] == m.wrong {
			log.Fatalf("row %d field %d accepted %q", m.row, m.col, m.wrong)
		}
	}
	must(os.Setenv("GOLEAN_RUNTIME_HEAD_TAIL", file.Name()))
	const data = "difftest/runtime/head-tail-index/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanHeadTailIndex", data+"export_test.go", data+"headtail_test.go"))
	fmt.Printf("Runtime head-tail: %d fixed Go and Lean fixtures rejected %d altered outputs\n", len(rows), len(mutations))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
