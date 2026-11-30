package main

import (
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Seed, Precision, Mode int
	Bytes                 []byte
	Want                  string
}

func finite(precision, exp uint32, mantissa uint64) []byte {
	b := make([]byte, 18)
	b[0], b[1] = 1, 2
	binary.BigEndian.PutUint32(b[2:], precision)
	binary.BigEndian.PutUint32(b[6:], exp)
	binary.BigEndian.PutUint64(b[10:], mantissa)
	return b
}

func main() {
	const bits = strconv.IntSize
	top := uint64(1) << (bits - 1)
	half := uint64(7) << (bits - 3)
	rows := []struct {
		label string
		fixture
		wrong string
	}{
		{"empty clears old state", fixture{1, 5, 4, nil, "0:0:0:false:0:0:0:0|"}, "4:-1:2:true:5:31:19:1|"},
		{"short finite publishes header", fixture{1, 5, 4, []byte{1, 2, 0, 0, 0, 10}, "0:-1:1:false:10:31:19:1|Float.GobDecode: buffer too small for finite form float"}, "4:-1:2:true:5:31:19:1|Float.GobDecode: buffer too small for finite form float"},
		{"nonfinite restores previous settings", fixture{1, 8, 4, []byte{1, 53, 0, 0, 0, 2}, "4:0:2:true:8:31:19:1|"}, "1:1:2:true:2:31:19:1|"},
		{"precision increase leaves mantissa", fixture{0, 8, 3, finite(2, 1, 1<<63), fmt.Sprintf("3:0:1:false:8:1:9223372036854775808:%d|", 64/bits)}, "3:0:1:false:8:1:0:0|"},
		{"halfway odd carry", fixture{0, 2, 0, finite(100, 1, 7<<61), fmt.Sprintf("0:1:1:false:2:2:%d:1|", top)}, fmt.Sprintf("0:1:1:false:2:1:%d:1|", top)},
		{"halfway even remains", fixture{0, 2, 0, finite(100, 1, 5<<61), fmt.Sprintf("0:-1:1:false:2:1:%d:1|", top)}, fmt.Sprintf("0:1:1:false:2:2:%d:1|", top)},
		{"inexact invalid mode panics", fixture{0, 2, 7, finite(100, 1, 7<<61), fmt.Sprintf("7:0:1:false:2:1:%d:1|panic:unreachable", half)}, fmt.Sprintf("7:0:1:false:2:1:%d:1|", half)},
	}
	file, err := os.CreateTemp("", "golean-float-gob-decode-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input strings.Builder
	for _, row := range rows {
		c := row.fixture
		must(enc.Encode(c))
		fmt.Fprint(&input, bits, " ", c.Seed, " ", c.Precision, " ", c.Mode)
		for _, b := range c.Bytes {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_FLOAT_GOB_DECODE", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatGobDecode", "difftest/math/big/float-gob-decode/testdata/decode_test.go"))
	for i, got := range check.LeanRows("godiff-math-big-float-gob-decode", len(rows), strings.NewReader(input.String())) {
		row := rows[i]
		if got != row.Want || got == row.wrong {
			log.Fatalf("%s: Lean %q, want %q", row.label, got, row.Want)
		}
	}
	log.Printf("%d independent gob rows rejected %d altered receipts", len(rows), len(rows))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
