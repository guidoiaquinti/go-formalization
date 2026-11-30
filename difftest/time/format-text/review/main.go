package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	fixed := []struct {
		N, Count       int
		A, B, C, Value string
		Want           string
	}{
		{1, 3, "a", "ab", "", "Ab", "false|panic|0:98|false:65,98|January|Monday"},
		{0, 2, "a", "x", "", "xy", "true|false|1:121|false:120,121|%!Month(0)|Sunday"},
		{12, 1, "a b", "", "", "a   b!", "true|false|-1:97,32,32,32,98,33|true:33|December|%!Weekday(12)"},
		{-1, 2, "   ", "", "", "", "false|true|1:|true:|%!Month(18446744073709551615)|%!Weekday(18446744073709551615)"},
		{6, 1, "x y", "", "", "x\ty", "true|false|-1:120,9,121|false:9,121|June|Saturday"},
		{13, 1, "\xc1", "", "", "\xe1", "false|false|-1:225|false:225|%!Month(13)|%!Weekday(13)"},
		{7, 0, "", "", "", "z", "true|panic|-1:122|true:122|July|%!Weekday(7)"},
		{2, 2, "a", "ab", "", "aBtail", "true|panic|0:66,116,97,105,108|true:66,116,97,105,108|February|Tuesday"},
		{math.MinInt, 1, "a\xff", "", "", "a\xff", ""},
	}
	// Machine-width input is cast to uint64 by both native diagnostic paths.
	minNative := int64(math.MinInt)
	fixed[len(fixed)-1].Want = fmt.Sprintf("true|true|0:|true:|%%!Month(%d)|%%!Weekday(%d)", uint64(minNative), uint64(minNative))
	f, err := os.CreateTemp("", "golean-time-text-review")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range fixed {
		fmt.Fprint(&input, c.N, " ", c.Count, " ", len(c.A), " ", len(c.B), " ", len(c.C))
		for _, part := range []string{c.A, c.B, c.C, c.Value} {
			for i := range len(part) {
				fmt.Fprint(&input, " ", part[i])
			}
		}
		fmt.Fprintln(&input)
		must(enc.Encode(struct {
			N, Count       int
			A, B, C, Value []byte
			Want           string
		}{c.N, c.Count, []byte(c.A), []byte(c.B), []byte(c.C), []byte(c.Value), c.Want}))
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-time-format-text", len(fixed), &input) {
		if got != fixed[i].Want {
			log.Fatalf("fixture %d: Lean %q expected %q", i, got, fixed[i].Want)
		}
	}
	must(os.Setenv("GOLEAN_TIME_FORMAT_TEXT", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanFormatText", "difftest/time/format-text/testdata/export_test.go", "difftest/time/format-text/testdata/text_test.go"))
	fmt.Printf("%d literal controls passed for time text helpers and diagnostic names\n", len(fixed))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
