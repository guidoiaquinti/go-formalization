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
	Input, Msg, Layout, LayoutElem, ValueElem []byte
	Want                                      string
}

func octets(s string) string {
	numbers := make([]string, len(s))
	for i := range numbers {
		numbers[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(numbers, ",")
}

func main() {
	cases := []struct{ input, message, quoted, duration, parseError string }{
		{"1.001h2µs", "", `"1.001h2\xc2\xb5s"`, "ok:3603600002000", `parsing time "1.001h2\xc2\xb5s" as "L": cannot parse "V" as "E"`},
		{"1\xff", " detail\x00", `"1\xff"`, "error:" + octets(`time: unknown unit "\xff" in duration "1\xff"`), "parsing time " + `"1\xff"` + " detail\x00"},
		{"-9223372036854775808ns", "", `"-9223372036854775808ns"`, "ok:-9223372036854775808", `parsing time "-9223372036854775808ns" as "L": cannot parse "V" as "E"`},
		{"\xef\xbf\xbd\x7f", "", `"\xef\xbf\xbd` + "\x7f" + `"`, "error:" + octets(`time: invalid duration "\xef\xbf\xbd`+"\x7f"+`"`), `parsing time "\xef\xbf\xbd` + "\x7f" + `" as "L": cannot parse "V" as "E"`},
	}
	var input bytes.Buffer
	f, err := os.CreateTemp("", "golean-review-duration-parse-*")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	want := make([]string, len(cases))
	for i, c := range cases {
		row := fixture{Input: []byte(c.input), Msg: []byte(c.message), Layout: []byte("L"), LayoutElem: []byte("E"), ValueElem: []byte("V")}
		row.Want = strings.Join([]string{c.duration, octets(c.quoted), octets("time: " + c.message + " " + c.quoted), octets(c.parseError)}, "|")
		want[i] = row.Want
		fmt.Fprint(&input, len(row.Input), " ", len(row.Msg), " ", len(row.Layout), " ", len(row.LayoutElem))
		for _, field := range [][]byte{row.Input, row.Msg, row.Layout, row.LayoutElem, row.ValueElem} {
			for _, b := range field {
				fmt.Fprint(&input, " ", b)
			}
		}
		fmt.Fprintln(&input)
		must(enc.Encode(row))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_DURATION_PARSE", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanDurationParse", "difftest/time/duration-parse/testdata/export_test.go",
		"difftest/time/duration-parse/testdata/duration_test.go"))
	var mismatches [4]int
	for i, got := range check.LeanRows("godiff-time-duration-parse", len(cases), &input) {
		if got != want[i] {
			log.Fatalf("fixture %d: got %q, want %q", i, got, want[i])
		}
		c := cases[i]
		fields := strings.Split(got, "|")
		mutants := [4]string{"ok:0", octets(`"` + c.input + `"`), octets(c.message + " " + c.quoted), octets("parsing time " + c.quoted + c.message)}
		for j, mutant := range mutants {
			if fields[j] != mutant {
				mismatches[j]++
			}
		}
	}
	if want := [4]int{4, 3, 4, 3}; mismatches != want {
		log.Fatalf("mutation mismatches %v, want %v", mismatches, want)
	}
	fmt.Printf("%d independent pinned Go and Lean fixtures, mutation mismatches %v\n", len(cases), mismatches)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
