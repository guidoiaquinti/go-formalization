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
	Name   []byte
	Offset int
	Want   string
}

func main() {
	const alpha = "-9223372036854775808"
	const omega = "9223372036854775807"
	cases := []struct {
		name, octets string
		offset       int
		shared       bool
	}{
		{"", "", -43200, true},
		{"", "", -43201, false},
		{"", "", 50400, true},
		{"", "", 54000, false},
		{"\xff\x00", "255,0", 50400, false},
	}
	f, err := os.CreateTemp("", "golean-review-fixed-zone-*")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	var input bytes.Buffer
	wants := make([]string, len(cases))
	for i, c := range cases {
		q := fmt.Sprintf("%s,%d,%s,%s,false", c.octets, c.offset, alpha, omega)
		state := fmt.Sprintf("%s:%s,%d,false:%s,0,false,false:%s,%s::%s;%s;%s", c.octets, c.octets, c.offset, alpha, alpha, omega, q, q, q)
		wants[i] = fmt.Sprintf("%t|%s|%s", c.shared, state, state)
		must(enc.Encode(fixture{[]byte(c.name), c.offset, wants[i]}))
		fmt.Fprint(&input, strconv.IntSize, " ", c.offset)
		for _, b := range []byte(c.name) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_FIXED_ZONE", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanFixedZone", "difftest/time/fixed-zone/testdata/export_test.go",
		"difftest/time/fixed-zone/testdata/fixed_test.go"))
	var wrongPublic, wrongPrivate int
	for i, got := range check.LeanRows("godiff-time-fixed-zone", len(cases), &input) {
		if got != wants[i] {
			log.Fatalf("fixture %d: got %q, want %q", i, got, wants[i])
		}
		fields := strings.Split(got, "|")
		if fields[0] == "true" {
			wrongPublic++
		}
		if fields[2] != strings.Replace(fields[2], ":"+alpha+",0,false,false", ":0,0,false,false", 1) {
			wrongPrivate++
		}
	}
	if wrongPublic != 2 || wrongPrivate != 5 {
		log.Fatalf("mutation mismatches %d,%d, want 2,5", wrongPublic, wrongPrivate)
	}
	fmt.Printf("%d independent pinned Go and Lean fixtures, mutation mismatches %d,%d\n", len(cases), wrongPublic, wrongPrivate)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
