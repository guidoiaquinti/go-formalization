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
	for writer := range 4 {
		for multi := range 2 {
			for colon := range 3 {
				for comma := range 3 {
					for indent := range 2 {
						fmt.Fprintln(&input, writer, multi, colon, comma, indent)
						if writer == 0 {
							want = append(want, "jsontext: invalid nil io.Writer")
							continue
						}
						available := 0
						if writer == 2 {
							available = 28
						}
						body := ""
						if indent == 1 {
							body = "32,32"
						} else if multi == 1 {
							body = "9"
						}
						want = append(want, fmt.Sprintf("%d 0 1 %d %t %t %t|%s", writer, available, multi == 1, colon == 2 || colon == 0 && multi == 1, comma == 2, body))
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-new-encoder", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, expected %q", i, got, want[i])
		}
	}
	checkReset()
	checkStateReset()
	if err := check.TestInPackage("encoding/json/jsontext", "TestGoLeanNewEncoder", "difftest/encoding/json/jsontext/new-encoder/testdata/new_test.go"); err != nil {
		log.Fatal(err)
	}
}

func checkReset() {
	var input bytes.Buffer
	var want []string
	for valid := range 2 {
		for alias := range 2 {
			for within := range 2 {
				for writer := range 4 {
					for multi := range 2 {
						fmt.Fprintln(&input, valid, alias, within, writer, multi)
						var result string
						switch {
						case valid == 0:
							result = "jsontext: invalid nil Encoder"
						case writer == 0:
							result = "jsontext: invalid nil io.Writer"
						case within == 1:
							result = "jsontext: cannot reset Encoder passed to json.MarshalerTo"
						default:
							capacity := 32 * (1 - alias)
							if writer == 2 {
								capacity = 28
							}
							indent := ""
							if multi == 1 {
								indent = "9"
							}
							result = fmt.Sprintf("%d 0 1 %d %t %t false|%s", writer, capacity, multi == 1, multi == 1, indent)
						}
						want = append(want, result)
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-new-encoder", len(want), &input, "reset") {
		if got != want[i] {
			log.Fatalf("reset row %d: Lean %q, expected %q", i, got, want[i])
		}
	}
}

func checkStateReset() {
	var input bytes.Buffer
	var want []string
	for writer := range 4 {
		for _, supplied := range []int{0, 32} {
			for multi := range 2 {
				fmt.Fprintln(&input, writer, supplied, multi)
				capacity, indent := supplied, ""
				if writer == 2 {
					capacity = 28
				}
				if multi == 1 {
					indent = "9"
				}
				want = append(want, fmt.Sprintf("%d 0 1 %d %t %t false|%s", writer, capacity, multi == 1, multi == 1, indent))
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-new-encoder", len(want), &input, "state-reset") {
		if got != want[i] {
			log.Fatalf("internal reset row %d: Lean %q, expected %q", i, got, want[i])
		}
	}
}
