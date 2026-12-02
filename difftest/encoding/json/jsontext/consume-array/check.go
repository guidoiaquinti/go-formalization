package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Input, Expected string
	Depth           int
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	add := func(input string, depth, end int, status string) {
		rows = append(rows, fixture{input, fmt.Sprintf("%d|%s", end+2, status), depth})
		fmt.Fprint(&wire, depth)
		for _, b := range []byte(input) {
			fmt.Fprint(&wire, " ", b)
		}
		fmt.Fprintln(&wire)
	}
	add("[ ]next", 1, 3, "ok")
	add("[", 1, 1, "eof")
	add("[true,  ", 1, 8, "eof")
	add("[true,]", 1, 6, "element/1")
	add("[tX]", 1, 2, "element/0")
	add("[null]", 10000, 6, "ok")
	add("[null]", 10001, 0, "depth")
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		spaces := []string{"", " ", "\t", "\r\n"}
		literals := []string{"true", "false", "null"}
		for i := range 20000 {
			first, second := literals[rng.Intn(3)], literals[rng.Intn(3)]
			prefix := "[" + spaces[rng.Intn(4)] + first
			space := spaces[rng.Intn(4)]
			switch i % 4 {
			case 0:
				value := prefix + "," + space + second + "]"
				add(value+"next", 1, len(value), "ok")
			case 1:
				before := prefix + space
				add(before+second+"]", 1, len(before), "delimiter")
			case 2:
				before := prefix + "," + space
				add(before+"tX]", 1, len(before)+1, "element/1")
			case 3:
				before := prefix + "," + space
				add(before, 1, len(before), "eof")
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-consume-array", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-consume-array-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = gob.NewEncoder(f).Encode(rows)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_CONSUME_ARRAY", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/jsontext", "TestGoLeanConsumeArray", "difftest/encoding/json/jsontext/consume-array/testdata/array_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
