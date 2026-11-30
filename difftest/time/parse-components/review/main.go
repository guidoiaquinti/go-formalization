package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Input     []byte
	Index     int
	Separator byte
	Fixed     bool
	Want      string
}

func main() {
	const exact = "9223372036854775808"
	const tooLarge = "9223372036854775809"
	wrapped := "0"
	if strconv.IntSize == 64 {
		wrapped = strconv.FormatInt(math.MinInt64, 10)
	}
	cases := []fixture{
		{[]byte("1x"), 1, ',', true, "false|true|49,120|bad:49,120|bad:49,120|1:120|bad"},
		{[]byte("1234"), 4, '.', true, "false|true|49,50,51,52|12:51,52|123:52|1234:|1234"},
		{[]byte(" \t 7"), -1, '\t', false, "panic|false|9,32,55|bad:32,9,32,55|bad:32,9,32,55|0:32,9,32,55|bad"},
		{[]byte("-"), 0, 0, false, "false|false|45|bad:45|bad:45|0:45|0"},
		{[]byte(exact), 0, 0, false, "true|false|" + wire(exact) + "|92:" + wire(exact[2:]) + "|922:" + wire(exact[3:]) + "|" + exact + ":|" + wrapped},
		{[]byte(tooLarge), 0, 0, false, "true|false|" + wire(tooLarge) + "|92:" + wire(tooLarge[2:]) + "|922:" + wire(tooLarge[3:]) + "|bad:|bad"},
		{[]byte("7x"), 0, ',', false, "true|true|55,120|7:120|7:120|7:120|bad"},
	}
	f, err := os.CreateTemp("", "golean-time-parse-control-")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range cases {
		fixed := 0
		if c.Fixed {
			fixed = 1
		}
		fmt.Fprint(&input, strconv.IntSize, " ", c.Index, " ", c.Separator, " ", fixed)
		for _, b := range c.Input {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(f.Close())
	var rejected [7]int
	for i, got := range check.LeanRows("godiff-time-parse-components", len(cases), &input) {
		c := cases[i]
		if got != c.Want {
			log.Fatalf("row %d got %q want %q", i, got, c.Want)
		}
		p := strings.Split(got, "|")
		wrong := [7]string{p[0], strconv.FormatBool(c.Separator == '.'), wire(strings.TrimLeft(string(c.Input), " \t")), p[3], p[4], p[5], p[6]}
		switch string(c.Input) {
		case " \t 7":
			wrong[0] = "false"
		case "1x":
			wrong[3] = "1:120"
		case "1234":
			wrong[4] = "12:51,52"
		case exact:
			wrong[5] = "bad:"
		case "-":
			wrong[6] = "bad"
		}
		for j, v := range wrong {
			if v != p[j] {
				rejected[j]++
			}
		}
	}
	if want := [7]int{1, 2, 1, 1, 1, 1, 1}; rejected != want {
		log.Fatalf("mutation counts %v want %v", rejected, want)
	}
	must(os.Setenv("GOLEAN_TIME_PARSE_COMPONENTS", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanParseComponents", "difftest/time/parse-components/testdata/export_test.go",
		"difftest/time/parse-components/testdata/parse_test.go"))
	fmt.Printf("time parse helpers: %d pinned Go and Lean cases, mutation counts %v\n", len(cases), rejected)
}

func wire(s string) string {
	var out []string
	for _, b := range []byte(s) {
		out = append(out, strconv.Itoa(int(b)))
	}
	return strings.Join(out, ",")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
