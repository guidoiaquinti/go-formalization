package main

import (
	"bytes"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var input bytes.Buffer
	var want []string
	for exported := range 2 {
		for reused := range 2 {
			for _, buffer := range []string{"", "", "[1]"} {
				for _, changes := range [][]int{nil, {1}, {3}, {1, 0, 3}, {3, 1, 2}} {
					fmt.Fprint(&input, exported, " ", reused, " ", len(buffer))
					octets := make([]string, len(buffer))
					for i, b := range []byte(buffer) {
						fmt.Fprint(&input, " ", b)
						octets[i] = strconv.Itoa(int(b))
					}
					dup, utf8 := false, false
					for _, c := range changes {
						fmt.Fprint(&input, " ", c)
						if c < 2 {
							dup = c == 1
						} else {
							utf8 = c == 3
						}
					}
					fmt.Fprintln(&input)
					want = append(want, fmt.Sprintf("%d 0 0 1 %t %t|%s", reused, dup, utf8, strings.Join(octets, ",")))
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-get-buffered-decoder", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, want[i])
		}
	}
	if err := check.TestInPackage("encoding/json/jsontext", "TestGoLeanGetBufferedDecoder",
		"difftest/encoding/json/jsontext/get-buffered-decoder/testdata/pool_test.go"); err != nil {
		log.Fatal(err)
	}
}
