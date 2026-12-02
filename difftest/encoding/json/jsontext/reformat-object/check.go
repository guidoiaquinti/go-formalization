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
	Input, Expected                 string
	Comma, Colon, Multi, Dup, Depth int
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	octets := func(raw string) string {
		var ss []string
		for _, b := range []byte(raw) {
			ss = append(ss, strconv.Itoa(int(b)))
		}
		return strings.Join(ss, ",")
	}
	add := func(input string, mask, depth, n int, status, output string) {
		comma, colon, multi, dup := mask&1, mask>>1&1, mask>>2&1, mask>>3&1
		rows = append(rows, fixture{input, fmt.Sprintf("%d|%s|%s", n, status, octets("p:"+output)), comma, colon, multi, dup, depth})
		fmt.Fprint(&wire, comma, " ", colon, " ", multi, " ", dup, " ", depth)
		for _, b := range []byte(input) {
			fmt.Fprint(&wire, " ", b)
		}
		fmt.Fprintln(&wire)
	}
	for mask := range 16 {
		comma, colon, indent, close := ",", ":", "", "}"
		if mask&1 != 0 {
			comma += " "
		}
		if mask&2 != 0 {
			colon += " "
		}
		if mask&4 != 0 {
			indent, close = "\n  ", "\n}"
		}
		add("{ } tail", mask, 1, 3, "ok", "{}")
		add("{ }", mask, 10001, 0, "depth", "")
		add("{ ", mask, 1, 2, "eof", "{")
		for _, first := range []string{"true", "null"} {
			for _, second := range []string{"false", "null"} {
				start := "{ \"a\" : " + first + " , "
				out := "{" + indent + `"a"` + colon + first + comma + indent
				for _, key := range []string{`"a"`, `"\u0061"`, `"b"`} {
					name := key
					if key == `"\u0061"` {
						name = `"a"`
					}
					rawName := start + key
					output := out + name
					if name == `"a"` && mask&8 == 0 {
						add(rawName+" : "+second+"}", mask, 1, len(start), "duplicate", output)
						continue
					}
					input := rawName + " : " + second + " }"
					add(input+" tail", mask, 1, len(input), "ok", output+colon+second+close)
					add(rawName+" "+second+"}", mask, 1, len(rawName)+1, "colon", output)
					add(rawName+": tX}", mask, 1, len(rawName)+3, "value", output+colon)
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-reformat-object", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-reformat-object-*")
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
	if err := os.Setenv("GOLEAN_REFORMAT_OBJECT", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/jsontext", "TestGoLeanReformatObject", "difftest/encoding/json/jsontext/reformat-object/testdata/object_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
