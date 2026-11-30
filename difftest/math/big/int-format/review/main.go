package main

import (
	"encoding/gob"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Value                                  string
	Nil                                    bool
	Verb                                   rune
	Flags, Width, Precision, Count, Writer int
	Raw                                    []byte
	Want                                   string
}

func main() {
	cases := []fixture{
		{"-31", false, 'X', 20, 8, -1, 3, 3, []byte{255}, "-0X0001F|\xff\xff\xff"},
		{"31", false, 'x', 31, 10, 4, 2, 3, []byte{0, 255}, "+0x001f   |\x00\xff\x00\xff"},
		{"0", false, 'O', 31, 16, 0, 4, 2, nil, "|"},
		{"0", true, 'λ', 31, 16, 4, 2, 0, []byte{'x'}, "%!λ(big.Int=<nil>)|xx"},
		{"0", true, 'v', 31, 16, 4, -1, 1, []byte{'y'}, "<nil>|"},
	}
	f, err := os.CreateTemp("", "golean-review-int-format-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for i := range cases {
		c := &cases[i]
		parts := strings.Split(c.Want, "|")
		c.Want = hex.EncodeToString([]byte(parts[0])) + "|" + hex.EncodeToString([]byte(parts[1]))
		nilValue := 0
		if c.Nil {
			nilValue = 1
		}
		fmt.Fprint(&input, c.Value, " ", nilValue, " ", int(c.Verb), " ", c.Flags, " ", c.Width, " ", c.Precision, " ", c.Count)
		for _, b := range c.Raw {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_BIG_INT_FORMAT", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanIntFormat", "difftest/math/big/int-format/testdata/format_test.go"))
	var mismatches [2]int
	for i, got := range check.LeanRows("godiff-math-big-int-format", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want {
			log.Fatalf("fixture %d: got %q, want %q", i, got, cases[i].Want)
		}
		parts := strings.Split(got, "|")
		formatMutants := []string{"-0X1F", "+0x1f", "0o0", "<nil>", "<nil>"}
		if parts[0] != hex.EncodeToString([]byte(formatMutants[i])) {
			mismatches[0]++
		}
		once := cases[i].Raw
		if cases[i].Count <= 0 {
			once = nil
		}
		if parts[1] != hex.EncodeToString(once) {
			mismatches[1]++
		}
	}
	if want := [2]int{4, 3}; mismatches != want {
		log.Fatalf("mutation mismatches %v, want %v", mismatches, want)
	}
	fmt.Printf("%d independent pinned Go and Lean fixtures, mutation mismatches %v\n", len(cases), mismatches)
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
