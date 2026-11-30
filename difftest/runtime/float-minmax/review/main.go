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
	Width int
	X, Y  uint64
	Want  string
}

type scenario struct {
	width                      int
	x, y, minimum, maximum     uint64
	wrongMinimum, wrongMaximum uint64
}

func main() {
	rows := []scenario{
		{32, 0, 0x80000000, 0x80000000, 0, 0, 0x80000000},
		{32, 0x80000000, 0, 0x80000000, 0, 0, 0x80000000},
		{32, 0x7fc00005, 0xff800001, 0xff800001, 0xff800001, 0x7fc00005, 0xffc00001},
		{32, 0xff800001, 0x3f800000, 0xff800001, 0xff800001, 0x3f800000, 0xffc00001},
		{32, 0xff800000, 0x80000001, 0xff800000, 0x80000001, 0x80000001, 0},
		{32, 0x007fffff, 0x00800000, 0x007fffff, 0x00800000, 0, 0x007fffff},
		{64, 0, 0x8000000000000000, 0x8000000000000000, 0, 0, 0x8000000000000000},
		{64, 0x8000000000000000, 0, 0x8000000000000000, 0, 0, 0x8000000000000000},
		{64, 0x7ff8000000000005, 0xfff0000000000001, 0xfff0000000000001, 0xfff0000000000001, 0x7ff8000000000005, 0xfff8000000000001},
		{64, 0xfff0000000000001, 0x3ff0000000000000, 0xfff0000000000001, 0xfff0000000000001, 0x3ff0000000000000, 0xfff8000000000001},
		{64, 0xfff0000000000000, 0x8000000000000001, 0xfff0000000000000, 0x8000000000000001, 0x8000000000000001, 0},
		{64, 0x3ff0000000000000, 0x3ff0000000000001, 0x3ff0000000000000, 0x3ff0000000000001, 0x3ff0000000000001, 0x3ff0000000000000},
	}
	var input bytes.Buffer
	f, err := os.CreateTemp("", "golean-float-minmax-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	encoder := gob.NewEncoder(f)
	expected := make([]string, 0, len(rows))
	for _, c := range rows {
		want := fmt.Sprintf("%d|%d|%d|%d", c.minimum, c.maximum, c.minimum, c.maximum)
		expected = append(expected, want)
		must(encoder.Encode(fixture{c.width, c.x, c.y, want}))
		fmt.Fprintln(&input, c.width, c.x, c.y)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_FLOAT_MINMAX", f.Name()))
	const data = "difftest/runtime/float-minmax/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanFloatMinMax", data+"export_test.go", data+"float_minmax_test.go"))
	rejected := 0
	for i, got := range check.LeanRows("godiff-runtime-float-minmax", len(rows), &input) {
		if got != expected[i] {
			log.Fatalf("row %d: got %q, want %q", i, got, expected[i])
		}
		for col, word := range strings.Split(got, "|") {
			wrong := rows[i].wrongMinimum
			if col%2 == 1 {
				wrong = rows[i].wrongMaximum
			}
			if word == strconv.FormatUint(wrong, 10) {
				log.Fatalf("row %d column %d accepted incorrect storage word %x", i, col, wrong)
			}
			rejected++
		}
	}
	if rejected != 48 {
		log.Fatalf("compared %d incorrect storage words, want 48", rejected)
	}
	log.Printf("%d independent storage pairs rejected %d incorrect outcomes", len(rows), rejected)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
