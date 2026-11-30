package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	tests := []struct {
		word, bit int
		want      [10]int
	}{
		{0x8000, 1, [10]int{0x8001, 0x8002, 0x8004, 0x8008, 0x8010, 0x8040, 0x8080, 0x8100, 0x8200, 0x8400}},
		{0xffff, 0, [10]int{0xfffe, 0xfffd, 0xfffb, 0xfff7, 0xffef, 0xffbf, 0xff7f, 0xfeff, 0xfdff, 0xfbff}},
	}
	const bridge = "difftest/cmd/compile/internal/ir/func-flag-setters/review/testdata/flags_test.go"
	if err := check.TestInPackage("cmd/compile/internal/ir", "TestGoLeanReviewFuncFlagSetters", bridge); err != nil {
		log.Fatal(err)
	}
	var input strings.Builder
	for _, test := range tests {
		fmt.Fprintln(&input, test.word, test.bit)
	}
	var noOp, overwrite [10]int
	for i, got := range check.LeanRows("godiff-compiler-ir-func-flag-setters", len(tests), strings.NewReader(input.String())) {
		test := tests[i]
		fields := strings.Split(got, ",")
		if len(fields) != len(test.want) {
			log.Fatalf("row %d fields: %q", i, got)
		}
		for j, want := range test.want {
			if fields[j] != strconv.Itoa(want) {
				log.Fatalf("row %d setter %d: Lean %s, want %d", i, j, fields[j], want)
			}
			if test.word != want {
				noOp[j]++
			}
			// An overwrite drops everything except the requested target bit.
			bit := test.word ^ want
			if test.bit*bit != want {
				overwrite[j]++
			}
		}
	}
	wantFailures := [10]int{2, 2, 2, 2, 2, 2, 2, 2, 2, 2}
	if noOp != wantFailures || overwrite != wantFailures {
		log.Fatalf("unexpected mutation counts %v and %v", noOp, overwrite)
	}
	fmt.Printf("%d literal transitions per setter, no-op and overwrite failures %v and %v\n", len(tests), noOp, overwrite)
}
