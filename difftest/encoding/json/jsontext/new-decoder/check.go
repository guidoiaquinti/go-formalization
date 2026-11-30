package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var input bytes.Buffer
	var want []string
	for reader := range 4 {
		var visit func([]int, bool, bool)
		visit = func(updates []int, dup, utf8 bool) {
			fmt.Fprint(&input, reader)
			for _, u := range updates {
				fmt.Fprint(&input, " ", u)
			}
			fmt.Fprintln(&input)
			if reader == 0 {
				want = append(want, "jsontext: invalid nil io.Reader")
			} else {
				want = append(want, fmt.Sprintf("%d 0 0 1 %t %t", reader, dup, utf8))
			}
			if len(updates) < 3 {
				for u := range 4 {
					if u < 2 {
						visit(append(updates, u), u == 1, utf8)
					} else {
						visit(append(updates, u), dup, u == 3)
					}
				}
			}
		}
		visit(nil, false, false)
	}
	for i, got := range check.LeanRows("godiff-jsontext-new-decoder", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, expected %q", i, got, want[i])
		}
	}
	checkReset()
	checkStateReset()
	if err := check.TestInPackage("encoding/json/jsontext", "TestGoLeanNewDecoder", "difftest/encoding/json/jsontext/new-decoder/testdata/new_test.go"); err != nil {
		log.Fatal(err)
	}
}

func checkReset() {
	var wire bytes.Buffer
	var expected []string
	for valid := range 2 {
		for alias := range 2 {
			for within := range 2 {
				for reader := range 2 {
					for _, options := range [][]int{nil, {1}, {3}, {1, 0, 3}, {3, 1, 2}} {
						fmt.Fprint(&wire, valid, " ", alias, " ", within, " ", reader)
						dup, utf8 := false, false
						for _, opt := range options {
							fmt.Fprint(&wire, " ", opt)
							if opt < 2 {
								dup = opt == 1
							} else {
								utf8 = opt == 3
							}
						}
						wire.WriteByte('\n')
						want := ""
						switch {
						case valid == 0:
							want = "jsontext: invalid nil Decoder"
						case reader == 0:
							want = "jsontext: invalid nil io.Reader"
						case within == 1:
							want = "jsontext: cannot reset Decoder passed to json.UnmarshalerFrom"
						default:
							want = fmt.Sprintf("1 0 0 1 %t %t %d", dup, utf8, 32*(1-alias))
						}
						expected = append(expected, want)
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-new-decoder", len(expected), &wire, "reset") {
		if got != expected[i] {
			log.Fatalf("reset row %d: Lean %q, expected %q", i, got, expected[i])
		}
	}
}

func checkStateReset() {
	var input bytes.Buffer
	var want []string
	for reader := range 4 {
		for buffered := range 2 {
			for options := range 3 {
				fmt.Fprint(&input, reader, " ", buffered)
				switch options {
				case 1:
					fmt.Fprint(&input, " 1 2")
				case 2:
					fmt.Fprint(&input, " 1 3")
				}
				input.WriteByte('\n')
				want = append(want, fmt.Sprintf("%d %d 0 1 %t %t", reader, 4*buffered, options != 0, options == 2))
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-new-decoder", len(want), &input, "state-reset") {
		if got != want[i] {
			log.Fatalf("internal reset row %d: Lean %q, expected %q", i, got, want[i])
		}
	}
}
