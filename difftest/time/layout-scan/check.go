package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	f, err := os.CreateTemp("", "golean-time-layout-scan-*")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	compare := func(label string, cases [][]byte) {
		var input bytes.Buffer
		for _, c := range cases {
			fmt.Fprint(&input, "0")
			for _, b := range c {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, want := range check.LeanRows("godiff-time-layout-scan", len(cases), &input) {
			must(enc.Encode(struct {
				Layout []byte
				Want   string
			}{cases[i], want}))
		}
		fmt.Printf("%s: %d Lean rows recorded\n", label, len(cases))
	}
	fixed := [][]byte{nil}
	for i := range 256 {
		fixed = append(fixed, []byte{byte(i)})
	}
	compare("empty and one byte", fixed)
	for block := range 16 {
		rows := make([][]byte, 0, 4096)
		for a := block * 16; a < (block+1)*16; a++ {
			for b := range 256 {
				rows = append(rows, []byte{byte(a), byte(b)})
			}
		}
		compare(fmt.Sprint("two-byte block ", block), rows)
	}
	tokens := []string{"January", "Jan", "Monday", "Mon", "MST", "01", "02", "03", "04", "05", "06", "002",
		"15", "1", "2006", "2", "_2006", "_2", "__2", "3", "4", "5", "PM", "pm",
		"-070000", "-07:00:00", "-0700", "-07:00", "-07", "Z070000", "Z07:00:00", "Z0700", "Z07:00", "Z07",
		".000", ".999", ",000", ",999", ".009", ",990", "Janx", "Monx", "Moné"}
	fixed = nil
	for _, token := range tokens {
		for end := 0; end <= len(token); end++ {
			for _, prefix := range []string{"", "literal ", "\xff", "literal _"} {
				for _, suffix := range []string{"", "z", "Z", "1", "0", "9", "\xff"} {
					fixed = append(fixed, []byte(prefix+token[:end]+suffix))
				}
			}
		}
	}
	for _, length := range []int{4095, 4096, 4097, 8192} {
		fixed = append(fixed, []byte("."+strings.Repeat("0", length)+"x"), []byte(","+strings.Repeat("9", length)+"0"))
	}
	compare("token boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		cases := make([][]byte, 20000)
		for i := range cases {
			raw := make([]byte, rng.Intn(35))
			rng.Read(raw)
			if i%2 == 0 {
				at := rng.Intn(len(raw) + 1)
				withToken := append(bytes.Clone(raw[:at]), tokens[rng.Intn(len(tokens))]...)
				raw = append(withToken, raw[at:]...)
			}
			cases[i] = raw
		}
		compare(fmt.Sprint("seed ", seed), cases)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_LAYOUT_SCAN", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanLayoutScan", "difftest/time/layout-scan/testdata/export_test.go",
		"difftest/time/layout-scan/testdata/layout_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
