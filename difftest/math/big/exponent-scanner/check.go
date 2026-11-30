package main

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Rune, Binary, Separators, Fault, FailUnread int
	Input                                       string
	Want                                        string
}

func main() {
	file, err := os.CreateTemp("", "golean-exponent-scanner-*")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for _, c := range rows {
			fmt.Fprint(&input, c.Rune, " ", c.Binary, " ", c.Separators, " ", c.Fault, " ", c.FailUnread)
			for _, b := range []byte(c.Input) {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-math-big-exponent-scanner", len(rows), strings.NewReader(input.String())) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d scanner rows\n", label, len(rows))
	}
	var fixed []fixture
	for _, s := range []string{"", "e", "e+", "E-", "p1", "P-1", "x", "e.x", "p+07_9!", "e+_1", "e1_", "E1__2", "e9999999999999999999999_", "e9223372036854775807", "e9223372036854775808", "e-9223372036854775808", "e-9223372036854775809", "e\xFF", "e-0", "e0_0_0"} {
		for binary := range 2 {
			for sep := range 2 {
				for fail := range 2 {
					for fault := -1; fault <= len(s); fault++ {
						fixed = append(fixed, fixture{Rune: len(fixed)%140 - 6, Binary: binary, Separators: sep, FailUnread: fail, Fault: fault, Input: s})
					}
				}
			}
		}
	}
	for r := -1; r <= 129; r++ {
		fixed = append(fixed, fixture{Rune: r, Fault: -1})
	}
	for _, r := range []int{0x301, 0xfffd, 0xffff, 0x1f600, 0x10ffff, 0x110000} {
		fixed = append(fixed, fixture{Rune: r, Fault: -1})
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				s := make([]byte, rng.Intn(37))
				const alphabet = "0123456789eEpP_+-!\xff"
				for j := range s {
					s[j] = alphabet[rng.Intn(len(alphabet))]
				}
				if len(s) > 0 && i%3 != 0 {
					s[0] = "eEpP"[rng.Intn(4)]
				}
				r := rng.Intn(0x110008) - 4
				if i%3 == 0 {
					r = rng.Intn(128)
				}
				rows[i] = fixture{Rune: r, Binary: rng.Intn(2), Separators: rng.Intn(2), Fault: rng.Intn(len(s)+2) - 1, FailUnread: rng.Intn(2), Input: string(s)}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_BIG_EXPONENT_SCANNER", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanExponentScanner", "difftest/math/big/exponent-scanner/testdata/scanner_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
