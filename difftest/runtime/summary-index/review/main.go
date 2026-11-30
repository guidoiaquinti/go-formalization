package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"runtime"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Level          int
	Lo, Hi, Offset uint64
	Want           string
}

const amd uint64 = 0xffff800000000000

func main() {
	rows := []struct {
		fixture
		field       int
		alternative string
	}{
		{fixture{4, 4194303, 4194304, 0, "0|17592181850112|0:1|4194296:4194304|281474976710655"}, 2, "0:2"},
		{fixture{4, 4194304, 4194305, 0, "1|17592186044416|1:2|4194304:4194312|281474976710655"}, 0, "0"},
		{fixture{0, 16383, 16385, 0, "0|281457796841472|0:1|0:32768|281474976710655"}, 3, "16376:16392"},
		{fixture{4, math.MaxUint64, math.MaxUint64, 0, "4398046511103|18446744073705357312|4398046511103:4398046511104|18446744073709551608:0|281474976710655"}, 3, "18446744073709551608:18446744073709551608"},
		{fixture{2, 1 << 63, 0, 0, "34359738368|0|34359738368:68719476736|9223372036854775808:0|281474976710655"}, 1, "9223372036854775808"},
		{fixture{1, 0, 0, 0, "0|0|0:8589934592|0:0|281474976710655"}, 4, "281474976710656"},
		{fixture{-2, 0, 0, 0, "fatal|fatal|fatal|fatal|281474976710655"}, 0, "0"},
		{fixture{9, 0, 0, 0, "fatal|fatal|fatal|fatal|281474976710655"}, 3, "0:0"},
		{fixture{4, amd + 4194303, amd + 4194304, amd, "0|18446620928403046400|0:1|18446603336225390584:18446603336225390592|140737488355327"}, 2, "0:2"},
		{fixture{4, amd + 4194304, amd + 4194305, amd, "1|18446620928407240704|1:2|18446603336225390592:18446603336225390600|140737488355327"}, 0, "4398012956673"},
		{fixture{0, amd + 16383, amd + 16385, amd, "0|140720308486144|0:1|18446603336221196288:18446603336221229056|140737488355327"}, 3, "18446603336221212664:18446603336221212680"},
		{fixture{4, amd - 1, amd - 1, amd, "4398046511103|18446603336217001984|4398046511103:4398046511104|18446603336221196280:18446603336221196288|140737488355327"}, 1, "18446744073705357312"},
		{fixture{2, amd - (1 << 63), amd, amd, "34359738368|18446603336221196288|34359738368:68719476736|9223231299366420480:18446603336221196288|140737488355327"}, 1, "0"},
		{fixture{1, amd, amd, amd, "0|18446603336221196288|0:8589934592|18446603336221196288:18446603336221196288|140737488355327"}, 4, "281474976710655"},
		{fixture{-2, amd, amd, amd, "fatal|fatal|fatal|fatal|140737488355327"}, 0, "0"},
		{fixture{9, amd, amd, amd, "fatal|fatal|fatal|fatal|140737488355327"}, 3, "0:0"},
	}
	f, err := os.CreateTemp("", "golean-summary-index-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	var offset uint64
	if runtime.GOARCH == "amd64" {
		offset = amd
	}
	for _, row := range rows {
		if row.Offset == offset {
			must(enc.Encode(row.fixture))
		}
		fmt.Fprintln(&input, row.Offset, row.Level, row.Lo, row.Hi)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_SUMMARY_INDEX_REVIEW", f.Name()))
	const dir = "difftest/runtime/summary-index/"
	must(check.TestInPackage("runtime", "TestGoLeanSummaryIndexIndependent", dir+"testdata/export_test.go", dir+"testdata/summary_test.go", dir+"review/testdata/summary_test.go"))
	for i, got := range check.LeanRows("godiff-runtime-summary-index", len(rows), &input) {
		row := rows[i]
		if got != row.Want || strings.Split(got, "|")[row.field] == row.alternative {
			log.Fatalf("row %d: got %q, want %q, alternative field %d=%q", i, got, row.Want, row.field, row.alternative)
		}
	}
	log.Print("8 native and 16 Lean literal rows rejected 16 alternatives")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
