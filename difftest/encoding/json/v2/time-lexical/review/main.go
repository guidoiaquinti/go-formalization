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
	Sec, Nsec           int64
	Magnitude, N        uint64
	Width, Flags        int
	Target              byte
	Input, Prefix, Want string
}

type expected struct {
	sign                    string
	magnitude               uint64
	applied, seconds, nanos int64
	padded, fraction        string
	parsed, parsedFraction  string
	body                    string
	negative                bool
	before, suffix          string
	suffixFound             bool
	decimal                 byte
}

func main() {
	rows := []struct {
		fixture
		expected
		field       int
		alternative string
	}{
		{fixture{Sec: math.MinInt64, Magnitude: math.MaxUint64, N: 7, Width: 3, Flags: 1, Target: 'x', Input: "12x", Prefix: "p"},
			expected{"p-", 1 << 63, 1, math.MinInt64, 0, "p007", "p.007", "120:false", "0:false", "12x", false, "12", "", true, 12}, 1, "0"},
		{fixture{Sec: 4, Nsec: 1, Magnitude: 1 << 63, N: 1200, Width: 4, Flags: 4, Target: '.', Input: ".5"},
			expected{"", 4, math.MinInt64, -5, 999999999, "1200", ".12", "0:false", "5000:true", ".5", false, "", ".5", true, 241}, 6, octets(".1200")},
		{fixture{Sec: -1, Nsec: 999999999, Magnitude: 1, N: 0, Width: 2, Flags: 1, Target: '.', Input: ".", Prefix: "x0"},
			expected{"x0-", 1, -1, 0, 1, "x000", "x0", "0:false", "0:false", ".", false, "", "", true, 0}, 8, "0:true"},
		{fixture{Width: 0, Target: 0, Input: "123x", Prefix: "\x00"},
			expected{"\x00", 0, 0, 0, 0, "\x000", "\x00", "0:false", "0:false", "123x", false, "123x", "", false, 12}, 11, ""},
		{fixture{Sec: -7, Magnitude: 7, N: 4, Width: 2, Flags: 6, Target: '+', Input: "+12"},
			expected{"-", 7, 7, 7, 0, "04", ".04", "0:false", "0:false", "12", false, "", "+12", true, 207}, 9, octets("+12") + ":false"},
		{fixture{Sec: -7, Magnitude: 7, N: 4, Width: 2, Target: 0, Input: "+12"},
			expected{"-", 7, 7, 7, 0, "04", ".04", "0:false", "0:false", "+12", false, "+12", "", false, 207}, 5, octets("4")},
		{fixture{Sec: 0, Nsec: 500000000, N: 9, Width: 1, Target: '-', Input: "-7"},
			expected{"", 0, 0, -1, 500000000, "9", ".9", "0:false", "0:false", "7", true, "", "7", true, 233}, 3, "0"},
		{fixture{Sec: math.MaxInt64, Magnitude: math.MaxUint64, N: 56, Width: 2, Target: '9', Input: "999"},
			expected{"", math.MaxInt64, -1, -math.MaxInt64, 0, "56", ".56", "99:true", "0:false", "999", false, "", "99", true, 99}, 2, "9223372036854775807"},
		{fixture{N: 12, Width: 2, Target: 'x', Input: ".123x", Prefix: "p"},
			expected{"p", 0, 0, 0, 0, "p12", "p.12", "0:false", "12:false", ".123x", false, ".123", "", true, 237}, 8, "12:true"},
		{fixture{Sec: -8, Magnitude: 1 << 63, Flags: 1, Width: 19, N: 1, Target: '8', Input: "98765432101234567890"},
			expected{"-", 8, math.MinInt64, 8, 0, "0000000000000000001", ".0000000000000000001", "9876543210123456789:true", "0:false", "98765432101234567890", false, "9", "765432101234567890", true, 98}, 7, "9876543210123456789:false"},
		{fixture{Width: 1, Target: '0', Input: "0", Prefix: "keep"},
			expected{"keep", 0, 0, 0, 0, "keep0", "keep", "0:true", "0:false", "0", false, "", "", true, 0}, 12, "48"},
	}
	f, err := os.CreateTemp("", "golean-jsonv2-time-lexical-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var wire bytes.Buffer
	for i := range rows {
		r := &rows[i]
		e := r.expected
		after := "-"
		if e.suffixFound {
			after = octets(e.suffix)
		}
		r.Want = fmt.Sprintf("%s|%d|%d|%d|%d|%s|%s|%s|%s|%s:%t|%s|%s|%d", octets(e.sign), e.magnitude, e.applied, e.seconds, e.nanos,
			octets(e.padded), octets(e.fraction), e.parsed, e.parsedFraction, octets(e.body), e.negative, octets(e.before), after, e.decimal)
		must(enc.Encode(r.fixture))
		fmt.Fprint(&wire, r.Sec, " ", r.Nsec, " ", r.Magnitude, " ", r.Width, " ", r.N, " ", r.Flags, " ", r.Target)
		for _, part := range []string{r.Input, r.Prefix} {
			fmt.Fprint(&wire, " -2")
			for _, b := range []byte(part) {
				fmt.Fprint(&wire, " ", b)
			}
		}
		fmt.Fprintln(&wire)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONV2_TIME_LEXICAL", f.Name()))
	const dir = "difftest/encoding/json/v2/time-lexical/"
	must(check.TestInPackage("encoding/json/v2", "TestGoLeanTimeLexicalIndependent", dir+"testdata/lexical_test.go", dir+"review/testdata/lexical_test.go"))
	for i, got := range check.LeanRows("godiff-jsonv2-time-lexical", len(rows), &wire) {
		r := rows[i]
		if got != r.Want || strings.Split(got, "|")[r.field] == r.alternative {
			log.Fatalf("row %d: got %q, want %q, alternative field %d=%q", i, got, r.Want, r.field, r.alternative)
		}
	}
	log.Print("11 native and Lean literal rows rejected 11 alternatives")
}

func octets(s string) string {
	parts := make([]string, len(s))
	for i, b := range []byte(s) {
		parts[i] = strconv.Itoa(int(b))
	}
	return strings.Join(parts, ",")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
