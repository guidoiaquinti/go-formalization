package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	A, B              string
	Rune, Size, Limit int
	Want              string
}

func main() {
	file, err := os.CreateTemp("", "go-lean-jsonwire-parse-compare-*.gob")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		write := func(s string) {
			for _, b := range []byte(s) {
				fmt.Fprint(&input, " ", b)
			}
		}
		for _, c := range rows {
			fmt.Fprint(&input, c.Rune, " ", c.Size, " ", c.Limit, " -2")
			write(c.A)
			fmt.Fprint(&input, " -2")
			write(c.B)
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-jsonwire-parse-compare", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d jsonwire comparison cases\n", label, len(rows))
	}
	samples := []string{"", "0", "01", "-1", "18446744073709551615", "18446744073709551616", "99999999999999999999",
		"123456789012345678901", "9x", "a", "a\x00", "\x80", "\xef", "�", "\uffff", "\ue000", "\U00010000", "\U0010ffff",
		"\u00e9/\U00010000/\uffff", "/a/b/c", "////", "abc/\xff/def", "\xef\xbf/zz"}
	var fixed []fixture
	for i, a := range samples {
		for j, b := range samples {
			for _, limit := range []int{0, 1, 2, 3, 4, 9, len(b), len(b) + 1} {
				fixed = append(fixed, fixture{A: a, B: b, Rune: []int{-1, 0, 0xfffd, 0x10ffff}[i%4], Size: j % 5, Limit: limit})
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				gen := func() string {
					b := make([]byte, rng.Intn(25))
					rng.Read(b)
					if i%4 == 0 {
						b = append([]byte("/a/"), append(b, []byte("/b")...)...)
					}
					return string(b)
				}
				a, b := gen(), gen()
				if i%3 == 0 {
					a = strconv.FormatUint(rng.Uint64(), 10)
				}
				if i%3 == 1 {
					b = "/" + samples[rng.Intn(len(samples))] + "/" + samples[rng.Intn(len(samples))]
				}
				if i%8 == 0 {
					a = "prefix" + a
					b = "prefix" + b
				}
				r := rng.Intn(0x110000)
				if i%3 == 0 {
					r = 0xfffd
				}
				rows[i] = fixture{A: a, B: b, Rune: r, Size: rng.Intn(6), Limit: rng.Intn(34)}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_JSONWIRE_PARSE_COMPARE", file.Name()))
	must(check.TestInPackage("encoding/json/internal/jsonwire", "TestGoLeanJSONWireParseCompare", "difftest/encoding/json/internal/jsonwire/parse-compare/testdata/parse_compare_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
