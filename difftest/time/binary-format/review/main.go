package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Wall, Ext                 uint64
	UTC                       bool
	Offset, LocalOffset, Size int
	Back, Data                []byte
}

func wire(data []byte) string {
	parts := make([]string, len(data))
	for i, b := range data {
		parts[i] = strconv.Itoa(int(b))
	}
	return strings.Join(parts, ",")
}

func main() {
	utc := []byte{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 255, 255}
	secondOffset := []byte{2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 199}
	local := []byte{2, 255, 255, 255, 255, 255, 255, 255, 254, 0, 0, 0, 3, 0, 0, 199}
	fixed := []byte{1, 0, 0, 0, 0, 0, 0, 0, 7, 0, 0, 0, 4, 0, 1}
	const offsetError = "Time.MarshalBinary: unexpected zone offset"
	const missing = "Time.UnmarshalBinary: no data"
	const invalid = "Time.UnmarshalBinary: invalid length"
	const unsupported = "Time.UnmarshalBinary: unsupported version"
	cases := []struct {
		fixture
		append, encode, decode string
	}{
		{fixture{UTC: true, LocalOffset: -60, Data: utc}, wire(utc) + "::false:", wire(utc), "0,0,0,0"},
		{fixture{Offset: -57, LocalOffset: -57, Back: bytes.Repeat([]byte{165}, 15), Data: local},
			wire(secondOffset) + ":" + wire(secondOffset[:15]) + ":false:", wire(secondOffset), "3,18446744073709551614,2,-57"},
		{fixture{Offset: -57, LocalOffset: 0, Size: 1, Back: bytes.Repeat([]byte{165}, 18), Data: fixed},
			"165," + wire(secondOffset) + ":165," + wire(secondOffset) + ",165:true:", wire(secondOffset), "4,7,3,60"},
		{fixture{Offset: -61, Size: 1, Back: []byte{32, 33}, Data: []byte{3, 9}},
			"32:32,33:true:" + offsetError, offsetError, unsupported},
		{fixture{UTC: true, Data: utc[:14]}, wire(utc) + "::false:", wire(utc), invalid},
		{fixture{UTC: true, Data: append(bytes.Clone(utc), 0)}, wire(utc) + "::false:", wire(utc), invalid},
		{fixture{UTC: true}, wire(utc) + "::false:", wire(utc), missing},
	}
	var input bytes.Buffer
	file, err := os.CreateTemp("", "time-binary-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := json.NewEncoder(file)
	for _, c := range cases {
		utcFlag := 0
		if c.UTC {
			utcFlag = 1
		}
		fmt.Fprint(&input, c.Wall, " ", c.Ext, " ", utcFlag, " ", c.Offset, " ", c.LocalOffset, " ", c.Size, " ", len(c.Back))
		for _, stream := range [][]byte{c.Back, c.Data} {
			for _, b := range stream {
				fmt.Fprint(&input, " ", b)
			}
		}
		fmt.Fprintln(&input)
		must(enc.Encode(struct {
			fixture
			Want string
		}{c.fixture, strings.Join([]string{c.append, c.encode, c.encode, c.decode, c.decode}, "|")}))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_TIME_BINARY_FORMAT", file.Name()))
	must(check.TestInPackage("time", "TestGoLeanBinaryFormat", "difftest/time/binary-format/testdata/export_test.go", "difftest/time/binary-format/testdata/binary_test.go"))
	rows := check.LeanRows("godiff-time-binary-format", len(cases), &input)
	for i, got := range rows {
		c := cases[i]
		if want := strings.Join([]string{c.append, c.encode, c.encode, c.decode, c.decode}, "|"); got != want {
			log.Fatalf("row %d: Lean %q, want %q", i, got, want)
		}
	}
	for _, m := range []struct {
		row, col int
		wrong    string
	}{
		{0, 1, wire(append([]byte{1}, make([]byte, 14)...))},
		{1, 0, wire(secondOffset) + ":" + wire(bytes.Repeat([]byte{165}, 15)) + ":false:"},
		{1, 2, wire(secondOffset[:15])},
		{0, 3, "0,0,2,-60"}, {1, 4, "3,18446744073709551614,3,199"}, {2, 3, "4,7,2,60"},
		{3, 4, invalid}, {4, 3, "0,0,0,0"}, {5, 4, "0,0,0,0"}, {6, 4, invalid},
	} {
		if strings.Split(rows[m.row], "|")[m.col] == m.wrong {
			log.Fatalf("row %d column %d accepted mutant", m.row, m.col)
		}
	}
	fmt.Println("Seven pinned and Lean fixtures reject ten incorrect observations.")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
