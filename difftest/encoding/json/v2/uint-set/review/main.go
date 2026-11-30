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
	Word, BitIndex, Low, First, Second uint64
	Initial, Index, Query              int
	Want                               string
}

func receipt(prefix string, words ...uint64) string {
	parts := make([]string, 11)
	for i := range parts {
		parts[i] = "0"
	}
	for i, word := range words {
		parts[i] = strconv.FormatUint(word, 10)
	}
	return prefix + "|" + strings.Join(parts, "|")
}

func main() {
	const high = uint64(1 << 63)
	rows := []struct {
		fixture
		reject string
	}{
		{fixture{Word: high, BitIndex: 63, Index: 63, Query: 63, Want: receipt("1|9223372036854775808|0|0|1|0|1|1", high)}, receipt("0|9223372036854775808|0|0|1|0|1|1", high)},
		{fixture{Word: 1, BitIndex: 64, Index: 64, Query: 64, Want: receipt("0|1|0|0|1|0|1|1", 0, 1)}, receipt("1|1|0|0|1|0|1|1", 0, 1)},
		{fixture{Word: 2, BitIndex: math.MaxUint64, Index: 128, Query: 127, Want: receipt("0|2|0|0|1|0|1|0", 0, 0, 1)}, receipt("0|9223372036854775810|0|0|1|0|1|0", 0, 0, 1)},
		{fixture{BitIndex: 63, Low: 1, First: high, Initial: 1, Index: 127, Query: 0, Want: receipt("0|9223372036854775808|1|1|0|0|1|1", 1, high)}, receipt("0|9223372036854775808|1|1|1|0|1|1", 1, high)},
		{fixture{Low: 1, First: 2, Second: 4, Initial: 2, Index: 703, Query: 65, Want: receipt("0|1|0|1|1|0|1|1", 1, 2, 4, 0, 0, 0, 0, 0, 0, 0, high)}, receipt("0|1|0|1|1|0|1|1", 1, 2, 4, 0, 0, 0, 0, 0, 0, high)},
		{fixture{Low: high, Index: 63, Query: 64, Want: receipt("0|1|1|0|0|0|1|0", high)}, receipt("0|1|1|1|0|0|1|1", high)},
	}
	f, err := os.CreateTemp("", "golean-jsonv2-uint-set-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r.fixture))
		fmt.Fprintln(&input, r.Word, r.BitIndex, r.Low, r.First, r.Second, r.Initial, r.Index, r.Query)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONV2_UINT_SET", f.Name()))
	must(os.Setenv("GOLEAN_JSONV2_UINT_SET_COUNT", strconv.Itoa(len(rows))))
	must(check.TestInPackage("encoding/json/v2", "TestGoLeanUIntSet", "difftest/encoding/json/v2/uint-set/testdata/uint_set_test.go"))
	for i, got := range check.LeanRows("godiff-jsonv2-uint-set", len(rows), &input) {
		r := rows[i]
		if got != r.Want || got == r.reject {
			log.Fatalf("row %d: Lean %q, want %q, reject %q", i, got, r.Want, r.reject)
		}
	}
	fmt.Printf("%d literal uint-set controls rejected %d altered outcomes\n", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
