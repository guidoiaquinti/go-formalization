package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	checkSingleBits()

	literals := []struct {
		flags uint16
		want  string
	}{
		{0, "0:1,0:2,0:4,0:8,0:16,0:32,0:64,0:128,0:256"},
		{0xa555, "1:42325,0:42327,1:42325,0:42333,1:42325,0:42357,1:42325,0:42453,1:42325"},
		{0xfffe, "0:65535,1:65534,1:65534,1:65534,1:65534,1:65534,1:65534,1:65534,1:65534"},
		{0xffff, "1:65535,1:65535,1:65535,1:65535,1:65535,1:65535,1:65535,1:65535,1:65535"},
	}
	var input, native strings.Builder
	for _, fixture := range literals {
		fmt.Fprintln(&input, fixture.flags)
		fmt.Fprintln(&native, fixture.flags, fixture.want)
	}
	must(os.Setenv("GOLEAN_EXPR_FLAGS_REVIEW", native.String()))
	must(check.TestInPackage("cmd/compile/internal/syntax", "TestGoLeanExprFlagsLiterals",
		"difftest/cmd/compile/internal/syntax/expr-flags/review/testdata/flags_test.go"))
	rows := check.LeanRows("godiff-compiler-syntax-expr-flags", len(literals), strings.NewReader(input.String()))
	for i, row := range rows {
		if row != literals[i].want {
			log.Fatalf("word %#x: Lean %q, want %q", literals[i].flags, row, literals[i].want)
		}
	}
	for column, wrong := range []string{"0:42325", "1:42325", "1:4", "0:42325", "1:16", "0:32", "1:64", "0:42454", "1:42069"} {
		if strings.Split(rows[1], ",")[column] == wrong {
			log.Fatalf("flag %d accepted an incorrect observation", column)
		}
	}
	fmt.Println("Four pinned Go and Lean flag literals reject nine incorrect observations")
}

func checkSingleBits() {
	words := []uint16{0, 0xffff}
	for bit := range 10 {
		words = append(words, 1<<bit)
	}
	var input, native strings.Builder
	for _, word := range words {
		fmt.Fprintln(&input, word)
		fmt.Fprint(&native, word, " ")
		fields := make([]string, 9)
		for bit := range fields {
			mask := uint16(1) << bit
			fields[bit] = fmt.Sprintf("%d:%d", (word&mask)>>bit, word|mask)
		}
		fmt.Fprintln(&native, strings.Join(fields, ","))
	}
	must(os.Setenv("GOLEAN_EXPR_FLAGS_REVIEW", native.String()))
	must(check.TestInPackage("cmd/compile/internal/syntax", "TestGoLeanExprFlagsLiterals",
		"difftest/cmd/compile/internal/syntax/expr-flags/review/testdata/flags_test.go"))

	var rejected [9][3]int
	for i, row := range check.LeanRows("godiff-compiler-syntax-expr-flags", len(words), strings.NewReader(input.String())) {
		word := words[i]
		fields := strings.Split(row, ",")
		if len(fields) != len(rejected) {
			log.Fatalf("word %#x: got %d flag fields", word, len(fields))
		}
		for bit, field := range fields {
			mask := uint16(1) << bit
			neighbor := mask << 1
			read := fmt.Sprint((word & mask) >> bit)
			set := fmt.Sprint(word | mask)
			gotRead, gotSet, _ := strings.Cut(field, ":")
			if gotRead != read || gotSet != set {
				log.Fatalf("word %#x bit %d: got %q, want %s:%s", word, bit, field, read, set)
			}
			if fmt.Sprint((word&neighbor)>>(bit+1)) != gotRead {
				rejected[bit][0]++
			}
			if fmt.Sprint(word|neighbor) != gotSet {
				rejected[bit][1]++
			}
			if fmt.Sprint(mask) != gotSet {
				rejected[bit][2]++
			}
		}
	}
	for bit, got := range rejected {
		if want := [3]int{2, 11, 10}; got != want {
			log.Fatalf("bit %d mutant failures %v, want %v", bit, got, want)
		}
	}
	fmt.Printf("%d separate flag fixtures reject adjacent getter, adjacent setter and overwrite mutations per bit: %v\n", len(words), rejected[0])
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
