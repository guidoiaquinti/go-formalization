package main

import (
	"bytes"
	"fmt"
	"log"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var wire bytes.Buffer
	var expected []bool
	for capacity := 0; capacity <= 128; capacity++ {
		for size := 0; size <= capacity; size++ {
			for depth := 1; depth <= 2; depth++ {
				for writer := range 3 {
					fmt.Fprintln(&wire, 0, writer, depth, size, capacity)
					expected = append(expected, writer != 0 && (depth == 1 || size*4 > capacity*3))
				}
			}
		}
	}
	const obj = uint64(1) << 63
	add := func(last uint64, data []byte, want bool) {
		fmt.Fprint(&wire, 1, " ", last)
		for _, b := range data {
			fmt.Fprint(&wire, " ", b)
		}
		fmt.Fprintln(&wire)
		expected = append(expected, want)
	}
	for a := range 256 {
		for b := range 256 {
			pair := string([]byte{byte(a), byte(b)})
			add(obj|2, []byte("value"+pair), pair == "ll" || pair == `""` || pair == "{}" || pair == "[]")
		}
	}
	for _, last := range []uint64{0, 1, obj, obj | 1, obj | 2, obj | 3} {
		for _, data := range []string{"", "l", "[", "ll", "[]", "a]", "qqllx"} {
			want := last == 0 || last == obj || last == obj|1 || last == obj|3 || last == obj|2 && (data == "ll" || data == "[]")
			add(last, []byte(data), want)
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-encoder-flush-policy", len(expected), &wire) {
		if got != strconv.FormatBool(expected[i]) {
			log.Fatalf("row %d: Lean %q, expected %t", i, got, expected[i])
		}
	}
	if err := check.TestInPackage("encoding/json/jsontext", "TestGoLeanEncoderFlushPolicy", "difftest/encoding/json/jsontext/encoder-flush-policy/testdata/flush_test.go"); err != nil {
		log.Fatal(err)
	}
}
