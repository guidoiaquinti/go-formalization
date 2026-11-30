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
	for _, initial := range []int{0, 10, 27, 30} {
		for _, b := range []int{-1, 0, 10, 27, 30} {
			for _, c := range []int{-1, 0, 10, 27, 30} {
				fmt.Fprintln(&input, initial, b, c)
				state, err := initial, ""
				for i, jump := range []int{b, c} {
					if jump < 0 {
						continue
					}
					prefix := []string{"17 at range loop break: ", "23 at range loop continue: "}[i]
					switch {
					case state == 27 || jump == 27:
						err = prefix + "prior"
					case state == 30:
						state = jump
					case jump != 30 && state != jump:
						err = prefix + "branch"
					}
					if err != "" {
						break
					}
				}
				if err == "" {
					err = fmt.Sprint(state)
				}
				want = append(want, err)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-html-template-join-range", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i+1, got, want[i])
		}
	}
	if err := check.TestInPackage("html/template", "TestGoLeanJoinRange",
		"difftest/html/template/join-range/testdata/range_test.go"); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d joinRange cases passed\n", len(want))
}
