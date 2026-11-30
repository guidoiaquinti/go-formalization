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

func main() {
	rows := []struct {
		width                     int
		x, y, union, intersection uint64
	}{
		{32, 0x80000000, 0, 0x80000000, 0},
		{32, 0x7f800041, 0x80400005, 0xffc00045, 1},
		{32, 0x7fc00055, 0x7f80000f, 0x7fc0005f, 0x7f800005},
		{64, 0x8000000000000000, 0, 0x8000000000000000, 0},
		{64, 0x7ff0000000000041, 0x8008000000000005, 0xfff8000000000045, 1},
		{64, 0x7ff8000000000055, 0x7ff000000000000f, 0x7ff800000000005f, 0x7ff0000000000005},
	}
	file, err := os.CreateTemp("", "golean-runtime-float-logic-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	var input bytes.Buffer
	var want []string
	for _, c := range rows {
		fmt.Fprintln(&input, c.width, c.x, c.y)
		result := fmt.Sprintf("%d|%d", c.union, c.intersection)
		want = append(want, result)
		must(encoder.Encode(fixture{c.width, c.x, c.y, result}))
	}
	must(file.Close())
	got := check.LeanRows("godiff-runtime-float-logic", len(rows), &input)
	for i, result := range got {
		if result != want[i] {
			log.Fatalf("fixture %d Lean=%q want=%q", i, result, want[i])
		}
	}
	mutations := []struct {
		row, col int
		word     uint64
	}{
		{0, 0, 0},
		{2, 0, 0x0040005a},
		{5, 0, 0x7ff8000000000000},
		{1, 1, 0xffc00045},
		{4, 1, 0},
		{5, 1, 0x7ff8000000000000},
	}
	for _, m := range mutations {
		if strings.Split(got[m.row], "|")[m.col] == strconv.FormatUint(m.word, 10) {
			log.Fatalf("fixture %d column %d accepted %#x", m.row, m.col, m.word)
		}
	}
	must(os.Setenv("GOLEAN_RUNTIME_FLOAT_LOGIC", file.Name()))
	const data = "difftest/runtime/float-logic/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanFloatLogic", data+"export_test.go", data+"logic_test.go"))
	fmt.Printf("Runtime float logic: %d fixed Go and Lean fixtures rejected %d altered outputs\n", len(rows), len(mutations))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
