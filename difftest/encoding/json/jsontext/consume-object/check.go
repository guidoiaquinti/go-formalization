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
	Depth, Allow    int
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	add := func(input string, depth, allow, end int, status, pointer string) {
		rows = append(rows, fixture{input, fmt.Sprintf("%d|%s|%s", end+2, status, pointer), depth, allow})
		fmt.Fprint(&wire, depth, " ", allow)
		for _, b := range []byte(input) {
			fmt.Fprint(&wire, " ", b)
		}
		fmt.Fprintln(&wire)
	}
	for allow := range 2 {
		add("{ }next", 1, allow, 3, "ok", "")
		add("{", 1, allow, 1, "eof", "")
		add("{ }", 10001, allow, 0, "depth", "")
		raw := `{"a":null,"\u0061":false}`
		if allow == 1 {
			add(raw, 1, allow, len(raw), "ok", "")
		} else {
			add(raw, 1, allow, 10, "duplicate", "/a")
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		spaces := []string{"", " ", "\t", "\r\n"}
		literals := []string{"true", "false", "null"}
		for i := range 20000 {
			first, second := literals[rng.Intn(3)], literals[rng.Intn(3)]
			prefix := "{" + spaces[rng.Intn(4)] + `"a":` + first + spaces[rng.Intn(4)]
			allow := rng.Intn(2)
			start := prefix + "," + spaces[rng.Intn(4)]
			switch i % 5 {
			case 0:
				value := start + `"b":` + second + "}"
				add(value+"next", 1, allow, len(value), "ok", "")
			case 1:
				value := start + `"a":` + second + "}"
				if allow == 1 {
					add(value, 1, allow, len(value), "ok", "")
				} else {
					add(value, 1, allow, len(start), "duplicate", "/a")
				}
			case 2:
				before := start + `"b"`
				add(before+second+"}", 1, allow, len(before), "colon", "/b")
			case 3:
				before := start + `"b":`
				add(before+"tX}", 1, allow, len(before)+1, "value", "/b")
			case 4:
				add(prefix+`"b":`+second+"}", 1, allow, len(prefix), "delimiter", "")
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-consume-object", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-consume-object-*")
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
	if err := os.Setenv("GOLEAN_CONSUME_OBJECT", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/jsontext", "TestGoLeanConsumeObject", "difftest/encoding/json/jsontext/consume-object/testdata/object_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
