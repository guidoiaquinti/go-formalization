package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	literals := []struct {
		word, next int
		want       string
	}{
		{0, 1, "0:1,0:4,0:64,0:128,0:2048,0:4096,0:16384"},
		{65535, 0, "1:65534,1:65531,1:65471,1:65407,1:63487,1:61439,1:49151"},
		{42325, 0, "1:42324,1:42321,1:42261,0:42325,0:42325,0:42325,0:42325"},
		{42325, 1, "1:42325,1:42325,1:42325,0:42453,0:44373,0:46421,0:58709"},
		{32768, 1, "0:32769,0:32772,0:32832,0:32896,0:34816,0:36864,0:49152"},
		{55493, 0, "1:55492,1:55489,1:55429,1:55365,1:53445,1:51397,1:39109"},
	}
	var in, native strings.Builder
	for _, c := range literals {
		fmt.Fprintln(&in, c.word, c.next)
		fmt.Fprintln(&native, c.word, c.next, c.want)
	}
	must(os.Setenv("GOLEAN_IR_AUX_FLAGS_REVIEW", native.String()))
	must(check.TestInPackage("cmd/compile/internal/ir", "TestGoLeanNameAuxFlagLiterals",
		"difftest/cmd/compile/internal/ir/name-aux-flags/review/testdata/flags_test.go"))
	rows := check.LeanRows("godiff-compiler-ir-name-aux-flags", len(literals), strings.NewReader(in.String()))
	for i, got := range rows {
		if got != literals[i].want {
			log.Fatalf("word %#x -> %d: got %q want %q", literals[i].word, literals[i].next, got, literals[i].want)
		}
	}
	for _, m := range []struct {
		row, col int
		wrong    string
	}{
		{0, 0, "0:2"}, {1, 1, "1:65535"}, {2, 2, "0:42325"}, {3, 3, "0:42325"},
		{4, 4, "0:2048"}, {5, 5, "1:55493"}, {5, 6, "1:16384"}, {1, 6, "1:0"},
	} {
		if strings.Split(rows[m.row], ",")[m.col] == m.wrong {
			log.Fatalf("row %d flag %d accepted incorrect observation", m.row, m.col)
		}
	}
	fmt.Println("Six pinned Go and Lean auxiliary flag fixtures reject eight incorrect observations")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
